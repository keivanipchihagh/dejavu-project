package models

import (
	"errors"
	"fmt"
	"time"
)

// Portfolio represents a collection of positions, cash, and associated trading activities
// managed as a single investment unit. It provides comprehensive tracking of financial
// performance, risk metrics, and portfolio-level statistics. A portfolio aggregates
// all positions and trades to provide a holistic view of investment performance.
type Portfolio struct {
	// === Identification ===

	// ID is the unique identifier for this portfolio.
	// This field is required and must be a non-empty string.
	// Used to reference this portfolio across the trading system.
	ID string `json:"id" validate:"required"`

	// AccountID is the unique identifier of the trading account that owns this portfolio.
	// This field is required and links the portfolio to its parent account.
	// Multiple portfolios can belong to the same account for strategy separation.
	AccountID string `json:"account_id" validate:"required"`

	// Name is a human-readable identifier for this portfolio.
	// This field is required and should be descriptive (e.g., "Growth Strategy", "Income Fund").
	// Used for display purposes and portfolio organization.
	Name string `json:"name" validate:"required"`

	// === Financial data ===
	// Core financial metrics representing the portfolio's current state

	// Cash is the amount of uninvested cash available in the portfolio.
	// Must be greater than or equal to 0. Represents buying power available
	// for new positions. Updated when trades are executed or cash is deposited/withdrawn.
	Cash float64 `json:"cash" validate:"gte=0"`

	// TotalValue is the current total market value of the entire portfolio.
	// Must be greater than or equal to 0. Calculated as:
	// Cash + Sum(Position Market Values) where Position Market Value = Quantity * CurrentPrice
	// This represents the portfolio's current net worth.
	TotalValue float64 `json:"total_value" validate:"gte=0"`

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

	// === Risk metrics ===
	// Statistical measures of portfolio risk and performance characteristics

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

	// === Performance tracking ===
	// Time-based performance metrics for different periods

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

	// === Risk management ===

	// RiskManager contains the risk management configuration and controls
	// applied to this portfolio. Can be nil if no specific risk management
	// is configured. When present, defines limits and constraints for
	// position sizing, drawdown limits, and other risk controls.
	RiskManager *RiskManager `json:"risk_manager"`

	// === Metadata ===

	// CreatedAt is the timestamp when this portfolio was first created.
	// Used for tracking portfolio age and historical analysis.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to portfolio data.
	// Updated whenever any portfolio metric changes due to:
	// - Trade execution affecting positions
	// - Market price changes affecting valuations
	// - Cash deposits or withdrawals
	// - Risk metric recalculations
	UpdatedAt time.Time `json:"updated_at"`

	// IsActive indicates whether this portfolio is currently active for trading.
	// When false, no new trades should be executed and existing positions
	// may be in the process of being closed. Used for portfolio lifecycle management.
	IsActive bool `json:"is_active"`
}

// NewPortfolio creates a new Portfolio with default values
func NewPortfolio(accountID, name string, initialCash float64, riskLevel RiskLevel) *Portfolio {
	now := time.Now()

	return &Portfolio{
		ID:              generatePortfolioID(),
		AccountID:       accountID,
		Name:            name,
		Cash:            initialCash,
		TotalValue:      initialCash,
		UnrealizedPnL:   0,
		RealizedPnL:     0,
		TotalPnL:        0,
		CurrentDrawdown: 0,
		MaxDrawdown:     0,
		SharpeRatio:     0,
		Volatility:      0,
		DailyPnL:        0,
		WeeklyPnL:       0,
		MonthlyPnL:      0,
		RiskManager:     NewRiskManager(riskLevel),
		CreatedAt:       now,
		UpdatedAt:       now,
		IsActive:        true,
	}
}

// generatePortfolioID generates a unique portfolio ID
func generatePortfolioID() string {
	return fmt.Sprintf("portfolio_%d", time.Now().UnixNano())
}

// Validate performs validation on the portfolio
func (p *Portfolio) Validate() error {
	if p.ID == "" {
		return errors.New("portfolio ID is required")
	}

	if p.AccountID == "" {
		return errors.New("account ID is required")
	}

	if p.Name == "" {
		return errors.New("portfolio name is required")
	}

	if p.Cash < 0 {
		return errors.New("cash cannot be negative")
	}

	if p.TotalValue < 0 {
		return errors.New("total value cannot be negative")
	}

	if p.RiskManager != nil {
		if err := p.RiskManager.Validate(); err != nil {
			return fmt.Errorf("invalid risk manager: %w", err)
		}
	}

	return nil
}

// UpdateTotalValue calculates and updates the total portfolio value
func (p *Portfolio) UpdateTotalValue(positions []*Position) {
	p.TotalValue = p.Cash

	for _, position := range positions {
		p.TotalValue += position.GetPositionValue()
	}

	p.UpdatedAt = time.Now()
}

// UpdatePnL calculates and updates all P&L metrics
func (p *Portfolio) UpdatePnL(positions []*Position) {
	p.UnrealizedPnL = 0
	p.TotalPnL = p.RealizedPnL

	for _, position := range positions {
		p.UnrealizedPnL += position.PnL
	}

	p.TotalPnL += p.UnrealizedPnL
	p.UpdatedAt = time.Now()
}

// UpdateDrawdown calculates and updates drawdown metrics
func (p *Portfolio) UpdateDrawdown(peakValue float64) {
	if peakValue <= 0 {
		return
	}

	if p.TotalValue > peakValue {
		// New peak reached
		p.CurrentDrawdown = 0
	} else {
		// Calculate current drawdown
		p.CurrentDrawdown = (peakValue - p.TotalValue) / peakValue * 100
	}

	// Update max drawdown if current is higher
	if p.CurrentDrawdown > p.MaxDrawdown {
		p.MaxDrawdown = p.CurrentDrawdown
	}

	p.UpdatedAt = time.Now()
}

// GetAvailableCash returns the available cash for trading
func (p *Portfolio) GetAvailableCash() float64 {
	return p.Cash
}

// GetPortfolioWeight returns the weight of a position in the portfolio
func (p *Portfolio) GetPortfolioWeight(position *Position) float64 {
	if p.TotalValue <= 0 {
		return 0
	}
	return position.GetPositionValue() / p.TotalValue
}

// CanAffordPosition checks if the portfolio can afford a new position
func (p *Portfolio) CanAffordPosition(positionValue float64) bool {
	return p.Cash >= positionValue
}

// DeductCash deducts cash from the portfolio
func (p *Portfolio) DeductCash(amount float64) error {
	if amount < 0 {
		return errors.New("amount cannot be negative")
	}

	if p.Cash < amount {
		return errors.New("insufficient cash")
	}

	p.Cash -= amount
	p.UpdatedAt = time.Now()
	return nil
}

// AddCash adds cash to the portfolio
func (p *Portfolio) AddCash(amount float64) error {
	if amount < 0 {
		return errors.New("amount cannot be negative")
	}

	p.Cash += amount
	p.UpdatedAt = time.Now()
	return nil
}

// GetRiskLevel returns the current risk level
func (p *Portfolio) GetRiskLevel() RiskLevel {
	if p.RiskManager == nil {
		return RiskLevelMedium // Default risk level
	}
	return p.RiskManager.GetRiskLevel()
}

// SetRiskLevel updates the risk level of the portfolio
func (p *Portfolio) SetRiskLevel(level RiskLevel) error {
	if p.RiskManager == nil {
		p.RiskManager = NewRiskManager(level)
		return nil
	}

	return p.RiskManager.SetRiskLevel(level)
}

// GetRiskMetrics returns current risk metrics
func (p *Portfolio) GetRiskMetrics() map[string]float64 {
	metrics := map[string]float64{
		"total_value":      p.TotalValue,
		"cash":             p.Cash,
		"unrealized_pnl":   p.UnrealizedPnL,
		"realized_pnl":     p.RealizedPnL,
		"total_pnl":        p.TotalPnL,
		"current_drawdown": p.CurrentDrawdown,
		"max_drawdown":     p.MaxDrawdown,
		"sharpe_ratio":     p.SharpeRatio,
		"volatility":       p.Volatility,
		"daily_pnl":        p.DailyPnL,
		"weekly_pnl":       p.WeeklyPnL,
		"monthly_pnl":      p.MonthlyPnL,
	}

	if p.RiskManager != nil {
		metrics["max_position_size"] = p.RiskManager.MaxPositionSize * 100
		metrics["max_portfolio_risk"] = p.RiskManager.MaxPortfolioRisk
		metrics["risk_per_trade"] = p.RiskManager.RiskPerTrade
	}

	return metrics
}

// String returns a string representation of the portfolio
func (p *Portfolio) String() string {
	return fmt.Sprintf("Portfolio{ID: %s, Name: %s, TotalValue: %.2f, Cash: %.2f, PnL: %.2f}",
		p.ID, p.Name, p.TotalValue, p.Cash, p.TotalPnL)
}
