package models

import (
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

// Portfolio represents a collection of positions, cash, and associated trading activities
// managed as a single investment unit. It provides comprehensive tracking of financial
// performance, risk metrics, and portfolio-level statistics. A portfolio aggregates
// all positions and trades to provide a holistic view of investment performance.
type Portfolio struct {
	// ID is the unique identifier for this portfolio.
	// This field is required and must be a non-empty string.
	// Used to reference this portfolio across the trading system.
	ID string `json:"id" validate:"required"`

	// Cash is the amount of uninvested cash available in the portfolio.
	// Must be greater than or equal to 0. Represents investment power available
	// for new positions. Updated when trades are executed or cash is deposited/withdrawn.
	Cash float64 `json:"cash" validate:"gte=0"`

	// TotalValue is the current total market value of the entire portfolio.
	// Must be greater than or equal to 0. Calculated as:
	// Cash + Sum(Position Market Values) where Position Market Value = Quantity * CurrentPrice
	// This represents the portfolio's current net worth.
	TotalValue float64 `json:"total_value" validate:"gte=0"`

	// PeakValue tracks the highest portfolio value achieved historically
	PeakValue float64 `json:"peak_value"`

	// UnrealizedPnL is the total unrealized profit/loss across all open positions.
	// Calculated as the sum of all position PnL values. Represents potential
	// profit/loss that would be realized if all positions were closed at current prices.
	// Can be positive (profit) or negative (loss).
	UnrealizedPnL float64 `json:"unrealized_pnl"`

	// RealizedPnL is the total realized profit/loss from all closed trades.
	// Represents actual profits/losses that have been locked in through trade execution.
	// This value only changes when positions are closed or partially closed.
	// Can be positive (profit) or negative (loss).
	RealizedPnL float64 `json:"realized_pnl"`

	// TotalPnL is the combined realized and unrealized profit/loss.
	// Calculated as: RealizedPnL + UnrealizedPnL
	// Represents the total portfolio performance since inception.
	// Can be positive (overall profit) or negative (overall loss).
	TotalPnL float64 `json:"total_pnl"`

	// CurrentDrawdown is the current decline from the portfolio's peak value.
	// Expressed as a percentage (e.g., -15.5 means 15.5% below peak).
	// Calculated as: ((Peak Value - Current Value) / Peak Value) * 100
	// Always negative or zero. Used to monitor current risk exposure.
	CurrentDrawdown float64 `json:"current_drawdown"`

	// MaxDrawdown is the maximum decline from peak value experienced historically.
	// Expressed as a percentage. Represents the worst-case historical performance.
	// Used as a key risk metric and for strategy evaluation.
	// Always negative or zero.
	MaxDrawdown float64 `json:"max_drawdown"`

	// SharpeRatio measures risk-adjusted returns of the portfolio.
	// Calculated as: (Portfolio Return - Risk-Free Rate) / Portfolio Volatility
	// Higher values indicate better risk-adjusted performance.
	// Typical range: -3.0 to +3.0, with >1.0 considered good.
	SharpeRatio float64 `json:"sharpe_ratio"`

	// Volatility measures the standard deviation of portfolio returns.
	// Expressed as annualized percentage (e.g., 0.20 means 20% annual volatility).
	// Higher values indicate more variable returns and higher risk.
	// Used for risk assessment and position sizing.
	Volatility float64 `json:"volatility"`

	// DailyPnL is the profit/loss for the current trading day.
	// Reset at the start of each trading day. Includes both realized
	// and unrealized PnL changes during the day.
	// Can be positive (daily profit) or negative (daily loss).
	DailyPnL float64 `json:"daily_pnl"`

	// WeeklyPnL is the profit/loss for the current trading week.
	// Reset at the start of each trading week. Provides intermediate-term
	// performance tracking between daily and monthly metrics.
	// Can be positive (weekly profit) or negative (weekly loss).
	WeeklyPnL float64 `json:"weekly_pnl"`

	// MonthlyPnL is the profit/loss for the current calendar month.
	// Reset at the start of each month. Used for monthly performance
	// reporting and longer-term trend analysis.
	// Can be positive (monthly profit) or negative (monthly loss).
	MonthlyPnL float64 `json:"monthly_pnl"`

	// These three fields track profit/loss performance over different time periods.
	// Used for performance reporting, analytics, and strategy evaluation.
	ActivePositions []*Position `json:"active_positions,omitempty"`

	// ClosedPositions is a slice of positions that have been fully closed.
	ClosedPositions []*Position `json:"closed_positions,omitempty"`

	// mu guards all mutable fields for concurrent access.
	mu sync.RWMutex `json:"-"`
}

// NewPortfolio creates a new Portfolio with default values
func NewPortfolio(initialCash float64) (*Portfolio, error) {
	if initialCash < 0 {
		return nil, errors.New("initial cash cannot be negative")
	}
	return &Portfolio{
		ID:              fmt.Sprintf("portfolio_%s", uuid.NewString()),
		Cash:            initialCash,
		TotalValue:      initialCash,
		PeakValue:       initialCash,
		CurrentDrawdown: 0,
		MaxDrawdown:     0,
		SharpeRatio:     0,
		Volatility:      0,
		DailyPnL:        0,
		WeeklyPnL:       0,
		MonthlyPnL:      0,
		ActivePositions: make([]*Position, 0),
		ClosedPositions: make([]*Position, 0),
	}, nil
}

// UpdateMetrics calculates and updates all portfolio metrics in one pass
func (p *Portfolio) UpdateMetrics() {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Calculate total value and unrealized PnL in single loop
	p.TotalValue = p.Cash
	p.UnrealizedPnL = 0

	for _, position := range p.ActivePositions {
		p.TotalValue += position.GetPositionValue()
		p.UnrealizedPnL += position.GetUnrealizedPnL()
	}

	// Update total PnL
	p.TotalPnL = p.RealizedPnL + p.UnrealizedPnL

	// Update peak value and drawdown
	p.updateDrawdown()

	// Clean up closed positions after updating metrics
	p.cleanUpClosedPositions()
}

// updateDrawdown calculates and updates drawdown metrics
func (p *Portfolio) updateDrawdown() {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Update peak value if current value is higher
	if p.TotalValue > p.PeakValue {
		p.PeakValue = p.TotalValue
		p.CurrentDrawdown = 0
	} else if p.PeakValue > 0 {
		// Calculate current drawdown as negative percentage
		p.CurrentDrawdown = ((p.PeakValue - p.TotalValue) / p.PeakValue) * -100
	}

	// Update max drawdown if current drawdown is worse (more negative)
	if p.CurrentDrawdown < p.MaxDrawdown {
		p.MaxDrawdown = p.CurrentDrawdown
	}
}

// GetAvailableCash returns the available cash for trading
func (p *Portfolio) GetAvailableCash() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash
}

// GetPortfolioWeight returns the weight of a position in the portfolio
func (p *Portfolio) GetPortfolioWeight(position *Position) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.TotalValue <= 0 {
		return 0
	}
	return position.GetPositionValue() / p.TotalValue // Fixed method call
}

// CanAffordPosition checks if the portfolio can afford a new position
func (p *Portfolio) CanAffordPosition(positionValue float64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash >= positionValue
}

// DeductCash deducts cash from the portfolio
func (p *Portfolio) DeductCash(amount float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if amount < 0 {
		return errors.New("amount cannot be negative")
	}

	if p.Cash < amount {
		return errors.New("insufficient cash")
	}

	p.Cash -= amount
	return nil
}

// AddCash adds cash to the portfolio
func (p *Portfolio) AddCash(amount float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if amount < 0 {
		return errors.New("amount cannot be negative")
	}

	p.Cash += amount
	return nil
}

// AddPosition adds a position to the portfolio
func (p *Portfolio) AddPosition(position *Position) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ActivePositions = append(p.ActivePositions, position)
}

// String returns a string representation of the portfolio
func (p *Portfolio) String() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return fmt.Sprintf("Portfolio{ID: %s, TotalValue: %.2f, Cash: %.2f, PnL: %.2f, Positions: %d}",
		p.ID, p.TotalValue, p.Cash, p.TotalPnL, len(p.ActivePositions))
}

// cleanUpClosedPositions iterates through active positions, moves closed ones
// to ClosedPositions, and compacts the active slice.
func (p *Portfolio) cleanUpClosedPositions() {
	p.mu.Lock()
	defer p.mu.Unlock()

	var activePositions []*Position
	for _, pos := range p.ActivePositions {
		if pos.IsClosed() {
			p.RealizedPnL += pos.GetUnrealizedPnL() // Realize PnL for closed position
			p.ClosedPositions = append(p.ClosedPositions, pos)
		} else {
			p.ActivePositions = append(activePositions, pos)
		}
	}
}
