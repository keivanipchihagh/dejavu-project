package models

import (
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Portfolio represents a collection of positions, cash, and trading activities
// managed as a single investment unit. All operations are thread-safe.
type Portfolio struct {
	// Unique identifier for this portfolio
	Id uuid.UUID `json:"id" validate:"required"`

	// Available uninvested cash
	Cash decimal.Decimal `json:"cash" validate:"gte=0"`

	// Current total market value (cash + position values)
	TotalValue decimal.Decimal `json:"total_value" validate:"gte=0"`

	// Highest portfolio value achieved historically
	PeakValue decimal.Decimal `json:"peak_value"`

	// Unrealized profit/loss across all open positions
	UnrealizedPnL decimal.Decimal `json:"unrealized_pnl"`

	// Realized profit/loss from closed trades
	RealizedPnL decimal.Decimal `json:"realized_pnl"`

	// Combined realized and unrealized profit/loss
	TotalPnL decimal.Decimal `json:"total_pnl"`

	// Current decline from peak value (percentage, negative)
	CurrentDrawdown decimal.Decimal `json:"current_drawdown"`

	// Maximum historical decline from peak (percentage, negative)
	MaxDrawdown decimal.Decimal `json:"max_drawdown"`

	// Current open position (nil if none)
	Position *Position `json:"position,omitempty"`

	// Guards mutable fields for concurrent access
	mu sync.RWMutex `json:"-"`
}

// NewPortfolio creates a new portfolio with the specified initial cash amount.
// Initializes all metrics to zero and sets the portfolio ID.
func NewPortfolio(initialCash decimal.Decimal) (*Portfolio, error) {
	if initialCash.LessThan(decimal.Zero) {
		return nil, errors.New("initial cash cannot be negative")
	}

	return &Portfolio{
		Id:              uuid.New(),
		Cash:            initialCash,
		TotalValue:      initialCash,
		PeakValue:       initialCash,
		UnrealizedPnL:   decimal.Zero,
		RealizedPnL:     decimal.Zero,
		TotalPnL:        decimal.Zero,
		CurrentDrawdown: decimal.Zero,
		MaxDrawdown:     decimal.Zero,
	}, nil
}

// UpdateMetrics recalculates all portfolio metrics based on current state.
// This method should be called whenever positions or cash changes.
func (p *Portfolio) UpdateMetrics() {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Calculate total value
	p.TotalValue = p.Cash
	if p.Position != nil && p.Position.IsOpen() {
		p.TotalValue = p.TotalValue.Add(p.Position.GetPositionValue())
	}

	// Update peak value if current value exceeds it
	if p.TotalValue.GreaterThan(p.PeakValue) {
		p.PeakValue = p.TotalValue
	}

	// Calculate unrealized PnL
	if p.Position != nil && p.Position.IsOpen() {
		p.UnrealizedPnL = p.Position.GetUnrealizedPnL()
	} else {
		p.UnrealizedPnL = decimal.Zero
	}

	// Calculate total PnL
	p.TotalPnL = p.RealizedPnL.Add(p.UnrealizedPnL)

	// Update drawdown metrics
	p.updateDrawdown()
}

// updateDrawdown calculates and updates drawdown metrics.
func (p *Portfolio) updateDrawdown() {
	if p.PeakValue.Equal(decimal.Zero) {
		p.CurrentDrawdown = decimal.Zero
		return
	}

	// Calculate current drawdown as percentage
	drawdown := p.PeakValue.Sub(p.TotalValue).Div(p.PeakValue).Mul(decimal.NewFromInt(100))
	p.CurrentDrawdown = drawdown.Neg() // Make it negative

	// Update max drawdown if current drawdown is worse
	if p.CurrentDrawdown.LessThan(p.MaxDrawdown) {
		p.MaxDrawdown = p.CurrentDrawdown
	}
}

// GetAvailableCash returns the current available cash (thread-safe).
func (p *Portfolio) GetAvailableCash() decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash
}

// GetPortfolioWeight calculates the weight of a position in the portfolio.
// Returns the percentage of total portfolio value represented by the position.
func (p *Portfolio) GetPortfolioWeight(position *Position) decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.TotalValue.Equal(decimal.Zero) {
		return decimal.Zero
	}

	positionValue := position.GetPositionValue()
	return positionValue.Div(p.TotalValue).Mul(decimal.NewFromInt(100))
}

// CanAffordPosition checks if the portfolio has enough cash to afford a position.
// Returns true if available cash is sufficient for the position value.
func (p *Portfolio) CanAffordPosition(positionValue decimal.Decimal) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash.GreaterThanOrEqual(positionValue)
}

// DeductCash reduces the available cash by the specified amount.
// Returns an error if the deduction would result in negative cash.
func (p *Portfolio) DeductCash(amount decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if amount.LessThan(decimal.Zero) {
		return errors.New("deduction amount cannot be negative")
	}

	if p.Cash.LessThan(amount) {
		return errors.New("insufficient cash for deduction")
	}

	p.Cash = p.Cash.Sub(amount)
	return nil
}

// AddCash increases the available cash by the specified amount.
// Returns an error if the amount is negative.
func (p *Portfolio) AddCash(amount decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if amount.LessThan(decimal.Zero) {
		return errors.New("cash addition amount cannot be negative")
	}

	p.Cash = p.Cash.Add(amount)
	return nil
}

// AddPosition adds a position to the portfolio.
// Replaces any existing position for the same symbol.
func (p *Portfolio) AddPosition(position *Position) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if position == nil {
		return errors.New("position cannot be nil")
	}

	p.Position = position
	return nil
}

// String returns a string representation of the portfolio.
func (p *Portfolio) String() string {
	return fmt.Sprintf("Portfolio{Id: %s, Cash: %s, TotalValue: %s, TotalPnL: %s}",
		p.Id, p.Cash.String(), p.TotalValue.String(), p.TotalPnL.String())
}
