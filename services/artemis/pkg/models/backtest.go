package models

import (
	"errors"
	"sync"
	"time"

	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// BacktestConfig defines the configuration parameters for running historical
// strategy backtests. This struct encapsulates all the settings needed to
// simulate trading strategy performance using historical market data, including
// capital constraints, transaction costs, risk management rules, and time periods.
type BacktestConfig struct {
	// InitialCapital is the starting capital amount for the backtest.
	// Represents the total funds available at the beginning of the simulation.
	// All position sizing and performance calculations are based on this amount.
	InitialCapital decimal.Decimal `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage,
	// expressed as a decimal. Applied to both buy and sell trades to simulate
	// realistic trading costs.
	// Example: A value of 0.001 represents a 0.1% commission per trade.
	CommissionPtc decimal.Decimal `json:"commission"`

	// SlippagePtc is the simulated difference between the expected and actual
	// execution price, expressed as a decimal. It represents the cost of market
	// impact and timing delays.
	// Applied against the trader (increases buy prices, decreases sell prices).
	// Example: A value of 0.0005 represents 0.05% slippage.
	SlippagePtc decimal.Decimal `json:"slippage_ptc"`
}

type Backtest struct {
	Id           uuid.UUID                  `json:"id"`
	Config       *BacktestConfig            `json:"config"`
	Position     *Position                  `json:"position"`
	Positions    []*Position                `json:"positions"`
	Trades       []*Trade                   `json:"trades"`
	Orders       []*Order                   `json:"orders"`
	Signals      []*Signal                  `json:"signals"`
	Candlesticks []hermesModels.CandleStick `json:"candlesticks"`

	Cash decimal.Decimal `json:"cash"`

	// Current state
	CurrentPrice decimal.Decimal `json:"current_price"`

	CurrentTime time.Time `json:"current_time"`
	CreatedAt   time.Time `json:"created_at"`

	// Guards mutable fields for concurrent access
	mu sync.RWMutex `json:"-"`
}

// DeductCash reduces the available cash by the specified amount.
// Returns an error if the deduction would result in negative cash.
func (b *Backtest) DeductCash(amount decimal.Decimal) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if amount.LessThan(decimal.Zero) {
		return errors.New("deduction amount cannot be negative")
	}

	if b.Cash.LessThan(amount) {
		return errors.New("insufficient cash for deduction")
	}

	b.Cash = b.Cash.Sub(amount)
	return nil
}

// AddCash increases the available cash by the specified amount.
// Returns an error if the amount is negative.
func (b *Backtest) AddCash(amount decimal.Decimal) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if amount.LessThan(decimal.Zero) {
		return errors.New("cash addition amount cannot be negative")
	}

	b.Cash = b.Cash.Add(amount)
	return nil
}

// GetCash returns the current available cash.
func (b *Backtest) GetCash() decimal.Decimal {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Cash
}

// CanAffordPosition checks if the portfolio has enough cash to afford a position.
// Returns true if available cash is sufficient for the position value.
func (b *Backtest) CanAffordPosition(positionValue decimal.Decimal) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Cash.GreaterThanOrEqual(positionValue)
}
