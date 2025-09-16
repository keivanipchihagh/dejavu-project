package models

import (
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

// GetTotalValue returns the total value of all filled orders (thread-safe).
func (b *Backtest) GetTotalValue() decimal.Decimal {
	b.mu.RLock()
	defer b.mu.RUnlock()

	total := decimal.Zero
	for _, order := range b.Orders {
		if order.IsFilled() {
			total = total.Add(order.GetTotalValue())
		}
	}
	return total
}

// // UpdateOrders updates the orders with the current price.
// func (b *Backtest) UpdateOrders(price decimal.Decimal, t time.Time) error {
// 	b.mu.Lock()
// 	defer b.mu.Unlock()

// 	for _, order := range b.Orders {
// 		if order.IsPending() {
// 			// Expire the order if it has an expiration date and it has passed
// 			if order.ExpiresAt != nil && order.ExpiresAt.Before(t) {
// 				order.Expire(t)
// 				continue
// 			}
// 		}
// 	}
// 	return nil
// }
