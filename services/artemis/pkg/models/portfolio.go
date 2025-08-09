package models

import (
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Portfolio represents a collection of positions, cash, and associated trading activities
// managed as a single investment unit. It provides comprehensive tracking of financial
// performance, risk metrics, and portfolio-level statistics. A portfolio aggregates
// all positions and trades to provide a holistic view of investment performance.
//
// Portfolio Management Features:
// 1. Cash Management: Track available cash for new positions
// 2. Position Tracking: Monitor current positions and their performance
// 3. Performance Metrics: Calculate P&L, drawdown, Sharpe ratio, volatility
// 4. Risk Management: Track maximum drawdown and portfolio weights
// 5. Time-based Analysis: Daily, weekly, and monthly performance tracking
//
// Thread Safety:
// All portfolio operations are thread-safe using read-write mutexes.
// Concurrent access is supported for real-time trading applications.
type Portfolio struct {
	// ID is the unique identifier for this portfolio.
	// Used to reference this portfolio across the trading system.
	// Format: "portfolio_" + UUID string
	// Enables portfolio tracking across multiple sessions and systems.
	ID string `json:"id" validate:"required"`

	// Cash is the amount of uninvested cash available in the portfolio.
	// Represents investment power available for new positions. Updated when trades are executed or cash is deposited/withdrawn.
	// Used for position sizing calculations and risk management.
	// Should be monitored to ensure sufficient liquidity for trading.
	Cash decimal.Decimal `json:"cash" validate:"gte=0"`

	// TotalValue is the current total market value of the entire portfolio.
	// Calculated as: Cash + Sum(Position Market Values) where Position Market Value = Quantity * CurrentPrice
	// This represents the portfolio's current net worth.
	// Updated in real-time as market prices change and trades are executed.
	// Used for performance tracking and portfolio valuation.
	TotalValue decimal.Decimal `json:"total_value" validate:"gte=0"`

	// PeakValue tracks the highest portfolio value achieved historically.
	// Used to calculate drawdown metrics and track peak performance.
	// Updated whenever TotalValue exceeds the current PeakValue.
	// Helps identify the best historical performance of the portfolio.
	// Used for drawdown calculations and performance analysis.
	PeakValue decimal.Decimal `json:"peak_value"`

	// UnrealizedPnL is the total unrealized profit/loss across all open positions.
	// Calculated as the sum of all position PnL values. Represents potential
	// profit/loss that would be realized if all positions were closed at current prices.
	// Can be positive (profit) or negative (loss).
	// Updated in real-time as market prices change.
	// Used for performance monitoring and risk assessment.
	UnrealizedPnL decimal.Decimal `json:"unrealized_pnl"`

	// RealizedPnL is the total realized profit/loss from all closed trades.
	// Represents actual profits/losses that have been locked in through trade execution.
	// This value only changes when positions are closed or partially closed.
	// Can be positive (profit) or negative (loss).
	// Used for performance analysis and tax reporting.
	RealizedPnL decimal.Decimal `json:"realized_pnl"`

	// TotalPnL is the combined realized and unrealized profit/loss.
	// Calculated as: RealizedPnL + UnrealizedPnL
	// Represents the total portfolio performance since inception.
	// Can be positive (overall profit) or negative (overall loss).
	// Used for overall performance evaluation and reporting.
	TotalPnL decimal.Decimal `json:"total_pnl"`

	// CurrentDrawdown is the current decline from the portfolio's peak value.
	// Expressed as a percentage (e.g., -15.5 means 15.5% below peak).
	// Calculated as: ((Peak Value - Current Value) / Peak Value) * 100
	// Always negative or zero. Used to monitor current risk exposure.
	// Updated whenever TotalValue or PeakValue changes.
	// Critical metric for risk management and performance evaluation.
	CurrentDrawdown decimal.Decimal `json:"current_drawdown"`

	// MaxDrawdown is the maximum decline from peak value experienced historically.
	// Expressed as a percentage. Represents the worst-case historical performance.
	// Used as a key risk metric and for strategy evaluation.
	// Always negative or zero.
	// Updated only when CurrentDrawdown exceeds the previous MaxDrawdown.
	// Important for risk assessment and strategy validation.
	MaxDrawdown decimal.Decimal `json:"max_drawdown"`

	// SharpeRatio measures risk-adjusted returns of the portfolio.
	// Calculated as: (Portfolio Return - Risk-Free Rate) / Portfolio Volatility
	// Higher values indicate better risk-adjusted performance.
	// Typical range: -3.0 to +3.0, with >1.0 considered good.
	// Updated periodically based on historical return data.
	// Used for performance evaluation and strategy comparison.
	SharpeRatio decimal.Decimal `json:"sharpe_ratio"`

	// Volatility measures the standard deviation of portfolio returns.
	// Expressed as annualized percentage (e.g., 0.20 means 20% annual volatility).
	// Used for risk assessment and position sizing.
	// Calculated from historical return data over a specified period.
	// Critical for risk management and portfolio optimization.
	Volatility decimal.Decimal `json:"volatility"`

	// DailyPnL is the profit/loss for the current trading day.
	// Reset at the start of each trading day. Includes both realized
	// and unrealized PnL changes during the day.
	// Can be positive (daily profit) or negative (daily loss).
	// Used for daily performance tracking and intraday risk management.
	// Helps identify daily trading patterns and performance trends.
	DailyPnL decimal.Decimal `json:"daily_pnl"`

	// WeeklyPnL is the profit/loss for the current trading week.
	// Reset at the start of each trading week. Provides intermediate-term
	// performance tracking between daily and monthly metrics.
	// Can be positive (weekly profit) or negative (weekly loss).
	// Used for weekly performance analysis and trend identification.
	// Helps evaluate weekly trading strategies and performance consistency.
	WeeklyPnL decimal.Decimal `json:"weekly_pnl"`

	// MonthlyPnL is the profit/loss for the current calendar month.
	// Reset at the start of each month. Used for monthly performance
	// reporting and longer-term trend analysis.
	// Can be positive (monthly profit) or negative (monthly loss).
	// Used for monthly performance reporting and strategy evaluation.
	// Important for long-term performance tracking and reporting.
	MonthlyPnL decimal.Decimal `json:"monthly_pnl"`

	// Position represents the current position for the symbol.
	// Since we're trading a single symbol, we only need one position.
	// Contains the current open position with all its details.
	// Used for position management and P&L calculations.
	// May be nil if no position is currently open.
	Position *Position `json:"position,omitempty"`

	// mu guards all mutable fields for concurrent access.
	// Ensures thread-safe operations on portfolio data.
	// Used for all read and write operations to prevent race conditions.
	// Critical for real-time trading applications with concurrent access.
	mu sync.RWMutex `json:"-"`
}

// NewPortfolio creates a new portfolio with the specified initial cash amount.
// Initializes all metrics to zero and sets the portfolio ID.
func NewPortfolio(initialCash decimal.Decimal) (*Portfolio, error) {
	if initialCash.LessThan(decimal.Zero) {
		return nil, errors.New("initial cash cannot be negative")
	}

	return &Portfolio{
		ID:              fmt.Sprintf("portfolio_%s", uuid.NewString()),
		Cash:            initialCash,
		TotalValue:      initialCash,
		PeakValue:       initialCash,
		UnrealizedPnL:   decimal.Zero,
		RealizedPnL:     decimal.Zero,
		TotalPnL:        decimal.Zero,
		CurrentDrawdown: decimal.Zero,
		MaxDrawdown:     decimal.Zero,
		SharpeRatio:     decimal.Zero,
		Volatility:      decimal.Zero,
		DailyPnL:        decimal.Zero,
		WeeklyPnL:       decimal.Zero,
		MonthlyPnL:      decimal.Zero,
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
	return fmt.Sprintf("Portfolio{ID: %s, Cash: %s, TotalValue: %s, TotalPnL: %s}",
		p.ID, p.Cash.String(), p.TotalValue.String(), p.TotalPnL.String())
}
