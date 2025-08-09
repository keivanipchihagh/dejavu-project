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
	Cash float64 `json:"cash" validate:"gte=0"`

	// TotalValue is the current total market value of the entire portfolio.
	// Calculated as: Cash + Sum(Position Market Values) where Position Market Value = Quantity * CurrentPrice
	// This represents the portfolio's current net worth.
	// Updated in real-time as market prices change and trades are executed.
	// Used for performance tracking and portfolio valuation.
	TotalValue float64 `json:"total_value" validate:"gte=0"`

	// PeakValue tracks the highest portfolio value achieved historically.
	// Used to calculate drawdown metrics and track peak performance.
	// Updated whenever TotalValue exceeds the current PeakValue.
	// Helps identify the best historical performance of the portfolio.
	// Used for drawdown calculations and performance analysis.
	PeakValue float64 `json:"peak_value"`

	// UnrealizedPnL is the total unrealized profit/loss across all open positions.
	// Calculated as the sum of all position PnL values. Represents potential
	// profit/loss that would be realized if all positions were closed at current prices.
	// Can be positive (profit) or negative (loss).
	// Updated in real-time as market prices change.
	// Used for performance monitoring and risk assessment.
	UnrealizedPnL float64 `json:"unrealized_pnl"`

	// RealizedPnL is the total realized profit/loss from all closed trades.
	// Represents actual profits/losses that have been locked in through trade execution.
	// This value only changes when positions are closed or partially closed.
	// Can be positive (profit) or negative (loss).
	// Used for performance analysis and tax reporting.
	RealizedPnL float64 `json:"realized_pnl"`

	// TotalPnL is the combined realized and unrealized profit/loss.
	// Calculated as: RealizedPnL + UnrealizedPnL
	// Represents the total portfolio performance since inception.
	// Can be positive (overall profit) or negative (overall loss).
	// Used for overall performance evaluation and reporting.
	TotalPnL float64 `json:"total_pnl"`

	// CurrentDrawdown is the current decline from the portfolio's peak value.
	// Expressed as a percentage (e.g., -15.5 means 15.5% below peak).
	// Calculated as: ((Peak Value - Current Value) / Peak Value) * 100
	// Always negative or zero. Used to monitor current risk exposure.
	// Updated whenever TotalValue or PeakValue changes.
	// Critical metric for risk management and performance evaluation.
	CurrentDrawdown float64 `json:"current_drawdown"`

	// MaxDrawdown is the maximum decline from peak value experienced historically.
	// Expressed as a percentage. Represents the worst-case historical performance.
	// Used as a key risk metric and for strategy evaluation.
	// Always negative or zero.
	// Updated only when CurrentDrawdown exceeds the previous MaxDrawdown.
	// Important for risk assessment and strategy validation.
	MaxDrawdown float64 `json:"max_drawdown"`

	// SharpeRatio measures risk-adjusted returns of the portfolio.
	// Calculated as: (Portfolio Return - Risk-Free Rate) / Portfolio Volatility
	// Higher values indicate better risk-adjusted performance.
	// Typical range: -3.0 to +3.0, with >1.0 considered good.
	// Updated periodically based on historical return data.
	// Used for performance evaluation and strategy comparison.
	SharpeRatio float64 `json:"sharpe_ratio"`

	// Volatility measures the standard deviation of portfolio returns.
	// Expressed as annualized percentage (e.g., 0.20 means 20% annual volatility).
	// Higher values indicate more variable returns and higher risk.
	// Used for risk assessment and position sizing.
	// Calculated from historical return data over a specified period.
	// Critical for risk management and portfolio optimization.
	Volatility float64 `json:"volatility"`

	// DailyPnL is the profit/loss for the current trading day.
	// Reset at the start of each trading day. Includes both realized
	// and unrealized PnL changes during the day.
	// Can be positive (daily profit) or negative (daily loss).
	// Used for daily performance tracking and intraday risk management.
	// Helps identify daily trading patterns and performance trends.
	DailyPnL float64 `json:"daily_pnl"`

	// WeeklyPnL is the profit/loss for the current trading week.
	// Reset at the start of each trading week. Provides intermediate-term
	// performance tracking between daily and monthly metrics.
	// Can be positive (weekly profit) or negative (weekly loss).
	// Used for weekly performance analysis and trend identification.
	// Helps evaluate weekly trading strategies and performance consistency.
	WeeklyPnL float64 `json:"weekly_pnl"`

	// MonthlyPnL is the profit/loss for the current calendar month.
	// Reset at the start of each month. Used for monthly performance
	// reporting and longer-term trend analysis.
	// Can be positive (monthly profit) or negative (monthly loss).
	// Used for monthly performance reporting and strategy evaluation.
	// Important for long-term performance tracking and reporting.
	MonthlyPnL float64 `json:"monthly_pnl"`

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

// NewPortfolio creates a new Portfolio with default values and validation.
// Initializes a portfolio with the specified starting cash amount.
// All performance metrics are initialized to zero or appropriate default values.
//
// Parameters:
//   - initialCash: The starting cash amount (must be non-negative)
//
// Returns:
//   - *Portfolio: A new portfolio instance with generated ID and initialized metrics
//   - error: Validation error if initialCash is negative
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
		Position:        nil,
	}, nil
}

// UpdateMetrics calculates and updates all portfolio metrics in one pass.
// This method performs a comprehensive update of all portfolio calculations
// including total value, P&L metrics, drawdown calculations, and position updates.
// Should be called after any significant portfolio changes (trades, price updates).
//
// Thread Safety: This method is thread-safe and can be called concurrently.
func (p *Portfolio) UpdateMetrics() {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Calculate total value and unrealized PnL for the position
	p.TotalValue = p.Cash
	p.UnrealizedPnL = 0

	if p.Position != nil {
		p.TotalValue += p.Position.GetPositionValue()
		p.UnrealizedPnL += p.Position.GetUnrealizedPnL()

		// If position is closed, update realized PnL
		if p.Position.IsClosed() {
			p.RealizedPnL += p.Position.GetUnrealizedPnL()
		}
	}

	// Update total PnL
	p.TotalPnL = p.RealizedPnL + p.UnrealizedPnL

	// Update peak value and drawdown
	p.updateDrawdown()
}

// updateDrawdown calculates and updates drawdown metrics.
// Updates PeakValue if current value exceeds it, and calculates
// CurrentDrawdown and MaxDrawdown based on peak performance.
//
// This is an internal method called by UpdateMetrics().
// Thread Safety: This method is thread-safe.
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

// GetAvailableCash returns the available cash for trading.
// Thread-safe method to access current cash balance.
//
// Returns:
//   - float64: The current available cash amount
func (p *Portfolio) GetAvailableCash() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash
}

// GetPortfolioWeight returns the weight of a position in the portfolio.
// Calculated as: Position Value / Total Portfolio Value
// Returns 0 if total value is zero to avoid division by zero.
//
// Parameters:
//   - position: The position to calculate weight for
//
// Returns:
//   - float64: The position weight as a percentage (0.0 to 1.0)
func (p *Portfolio) GetPortfolioWeight(position *Position) float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.TotalValue <= 0 {
		return 0
	}
	return position.GetPositionValue() / p.TotalValue // Fixed method call
}

// CanAffordPosition checks if the portfolio can afford a new position.
// Compares available cash against the required position value.
//
// Parameters:
//   - positionValue: The value of the position to check affordability for
//
// Returns:
//   - bool: True if portfolio has sufficient cash, false otherwise
func (p *Portfolio) CanAffordPosition(positionValue float64) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Cash >= positionValue
}

// DeductCash deducts cash from the portfolio.
// Validates the amount and ensures sufficient cash is available.
// Thread-safe operation that updates cash balance.
//
// Parameters:
//   - amount: The amount to deduct (must be non-negative)
//
// Returns:
//   - error: Error if amount is negative or insufficient cash available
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

// AddCash adds cash to the portfolio.
// Validates the amount and updates cash balance.
// Thread-safe operation for cash management.
//
// Parameters:
//   - amount: The amount to add (must be non-negative)
//
// Returns:
//   - error: Error if amount is negative
func (p *Portfolio) AddCash(amount float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if amount < 0 {
		return errors.New("amount cannot be negative")
	}

	p.Cash += amount
	return nil
}

// AddPosition adds or updates the position in the portfolio.
// Validates that only one position can be open at a time.
// Thread-safe operation for position management.
//
// Parameters:
//   - position: The position to add or update
//
// Returns:
//   - error: Error if portfolio already has an open position
func (p *Portfolio) AddPosition(position *Position) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Position != nil && !p.Position.IsClosed() {
		return errors.New("portfolio already has an open position")
	}
	p.Position = position
	return nil
}

// String returns a string representation of the portfolio for debugging and logging.
// Includes key portfolio metrics in a readable format.
//
// Returns:
//   - string: Formatted string representation of the portfolio
func (p *Portfolio) String() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return fmt.Sprintf("Portfolio{ID: %s, TotalValue: %.2f, Cash: %.2f, PnL: %.2f, Position: %s}",
		p.ID, p.TotalValue, p.Cash, p.TotalPnL, p.Position.String())
}
