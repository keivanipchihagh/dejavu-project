package models

import (
	"errors"
	"fmt"
	"time"
)

// Portfolio represents a trading portfolio with comprehensive risk management
type Portfolio struct {
	ID        string `json:"id" validate:"required"`
	AccountID string `json:"account_id" validate:"required"`
	Name      string `json:"name" validate:"required"`

	// Financial data
	Cash          float64 `json:"cash" validate:"gte=0"`
	TotalValue    float64 `json:"total_value" validate:"gte=0"`
	UnrealizedPnL float64 `json:"unrealized_pnl"`
	RealizedPnL   float64 `json:"realized_pnl"`
	TotalPnL      float64 `json:"total_pnl"`

	// Risk metrics
	CurrentDrawdown float64 `json:"current_drawdown"`
	MaxDrawdown     float64 `json:"max_drawdown"`
	SharpeRatio     float64 `json:"sharpe_ratio"`
	Volatility      float64 `json:"volatility"`

	// Performance tracking
	DailyPnL   float64 `json:"daily_pnl"`
	WeeklyPnL  float64 `json:"weekly_pnl"`
	MonthlyPnL float64 `json:"monthly_pnl"`

	// Risk management
	RiskManager *RiskManager `json:"risk_manager"`

	// Metadata
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	IsActive  bool      `json:"is_active"`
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
