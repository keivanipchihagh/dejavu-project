package models

import (
	"errors"
	"fmt"
	"time"
)

// RiskLevel represents the risk tolerance level
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
)

// RiskManager defines comprehensive risk management parameters and controls
// for trading strategies and portfolios. This struct encapsulates various
// risk limits and constraints to protect against excessive losses and
// ensure prudent risk management across different dimensions of trading risk.
type RiskManager struct {
	// === Position-level risk controls ===
	// These controls limit individual position exposure

	// MaxPositionSize is the maximum dollar value allowed for any single position.
	// Must be greater than or equal to 0. A value of 0 means no limit is enforced.
	// Example: 10000.0 limits any position to $10,000 maximum value.
	MaxPositionSize float64 `json:"max_position_size" validate:"gte=0"`

	// MaxPositionValue is an alternative way to limit position size by total market value.
	// Must be greater than or equal to 0. Used when position sizing needs to account
	// for the current market value rather than the initial investment.
	MaxPositionValue float64 `json:"max_position_value" validate:"gte=0"`

	// MaxPositionQuantity limits the number of shares/units in any single position.
	// Must be greater than or equal to 0. Useful for controlling physical exposure
	// in addition to dollar-based limits.
	MaxPositionQuantity int64 `json:"max_position_quantity" validate:"gte=0"`

	// === Portfolio-level risk controls ===
	// These controls manage overall portfolio risk and exposure

	// MaxPortfolioRisk is the maximum percentage of portfolio at risk at any time.
	// Must be between 0 and 1. Represents the maximum percentage of portfolio
	// value that can be exposed to potential loss simultaneously.
	// Example: 25.0 means max 25% of portfolio can be at risk.
	MaxPortfolioRisk float64 `json:"max_portfolio_risk" validate:"gte=0,lte=1"`

	// MaxDrawdown is the maximum allowable decline from portfolio peak value.
	// Must be between 0 and 1 (percentage). When exceeded, all positions
	// may be closed or new positions restricted.
	// Example: 15.0 means stop trading if portfolio drops 15% from peak.
	MaxDrawdown float64 `json:"max_drawdown" validate:"gte=0,lte=1"`

	// MaxDailyLoss is the maximum dollar loss allowed in a single trading day.
	// Must be greater than or equal to 0. When reached, trading may be halted
	// for the remainder of the day.
	MaxDailyLoss float64 `json:"max_daily_loss" validate:"gte=0"`

	// MaxWeeklyLoss is the maximum dollar loss allowed in a single trading week.
	// Must be greater than or equal to 0. Provides longer-term loss protection
	// beyond daily limits.
	MaxWeeklyLoss float64 `json:"max_weekly_loss" validate:"gte=0"`

	// === Risk per trade controls ===
	// These controls limit the risk exposure of individual trades

	// RiskPerTrade is the maximum percentage of portfolio that can be risked
	// on any single trade. Must be between 0 and 1.
	// Example: 2.0 means no single trade can risk more than 2% of portfolio.
	RiskPerTrade float64 `json:"risk_per_trade" validate:"gte=0,lte=1"`

	// MaxRiskPerSymbol is the maximum percentage of portfolio that can be
	// risked across all positions in a single symbol. Must be between 0 and 1.
	// Prevents over-concentration in any single asset.
	MaxRiskPerSymbol float64 `json:"max_risk_per_symbol" validate:"gte=0,lte=1"`

	// === Correlation and diversification controls ===
	// These controls manage portfolio diversification and reduce concentration risk

	// MaxCorrelation is the maximum allowed correlation between portfolio positions.
	// Must be between 0 and 1. Higher values allow more correlated positions,
	// lower values enforce greater diversification.
	// Example: 0.7 means positions with correlation > 0.7 may be restricted.
	MaxCorrelation float64 `json:"max_correlation" validate:"gte=0,lte=1"`

	// MinDiversification is the minimum number of different assets/positions
	// required in the portfolio. Must be at least 1.
	// Ensures the portfolio doesn't become too concentrated in few assets.
	MinDiversification int `json:"min_diversification" validate:"gte=1"`

	// === Volatility controls ===
	// These controls manage exposure to highly volatile assets

	// MaxVolatility is the maximum allowed volatility for assets in the portfolio.
	// Must be greater than or equal to 0. Measured as annualized standard deviation.
	// Example: 0.25 means assets with >25% annual volatility are restricted.
	MaxVolatility float64 `json:"max_volatility" validate:"gte=0"`

	// VolatilityLookback is the number of periods used to calculate volatility.
	// Must be at least 1. Determines the time window for volatility calculations.
	// Example: 20 uses the last 20 trading days for volatility measurement.
	VolatilityLookback int `json:"volatility_lookback" validate:"gte=1"`

	// === Time-based controls ===
	// These controls manage the duration of position holdings

	// MaxHoldingPeriod is the maximum time a position can be held.
	// Positions held longer than this may be automatically closed.
	// Use 0 for no time limit.
	MaxHoldingPeriod time.Duration `json:"max_holding_period"`

	// MinHoldingPeriod is the minimum time a position must be held before closing.
	// Prevents excessive churning and transaction costs.
	// Use 0 for no minimum holding period.
	MinHoldingPeriod time.Duration `json:"min_holding_period"`

	// === Risk level configuration ===

	// RiskLevel defines the overall risk appetite and tolerance level.
	// This field is required and must be a valid RiskLevel value.
	// Used to calibrate other risk parameters and set default values.
	RiskLevel RiskLevel `json:"risk_level" validate:"required"`

	// === Metadata ===

	// CreatedAt is the timestamp when this risk manager configuration was created.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to risk parameters.
	// Updated whenever any risk control parameter is changed.
	UpdatedAt time.Time `json:"updated_at"`

	// IsActive indicates whether this risk manager is currently enforcing controls.
	// When false, risk checks may be bypassed (use with extreme caution).
	IsActive bool `json:"is_active"`
}

// NewRiskManager creates a new RiskManager with default values
func NewRiskManager(riskLevel RiskLevel) *RiskManager {
	now := time.Now()

	// Set defaults based on risk level
	var maxPositionSize, maxPortfolioRisk, riskPerTrade float64
	var maxDrawdown, maxDailyLoss, maxWeeklyLoss float64

	switch riskLevel {
	case RiskLevelLow:
		maxPositionSize = 0.05  // 5% of portfolio
		maxPortfolioRisk = 0.10 // 10% max portfolio risk
		riskPerTrade = 0.01     // 1% risk per trade
		maxDrawdown = 0.05      // 5% max drawdown
		maxDailyLoss = 0.02     // 2% max daily loss
		maxWeeklyLoss = 0.05    // 5% max weekly loss
	case RiskLevelMedium:
		maxPositionSize = 0.10  // 10% of portfolio
		maxPortfolioRisk = 0.20 // 20% max portfolio risk
		riskPerTrade = 0.02     // 2% risk per trade
		maxDrawdown = 0.10      // 10% max drawdown
		maxDailyLoss = 0.05     // 5% max daily loss
		maxWeeklyLoss = 0.10    // 10% max weekly loss
	case RiskLevelHigh:
		maxPositionSize = 0.20  // 20% of portfolio
		maxPortfolioRisk = 0.30 // 30% max portfolio risk
		riskPerTrade = 0.03     // 3% risk per trade
		maxDrawdown = 0.15      // 15% max drawdown
		maxDailyLoss = 0.08     // 8% max daily loss
		maxWeeklyLoss = 0.15    // 15% max weekly loss
	default:
		maxPositionSize = 0.10
		maxPortfolioRisk = 0.20
		riskPerTrade = 0.02
		maxDrawdown = 0.10
		maxDailyLoss = 0.05
		maxWeeklyLoss = 0.10
	}

	return &RiskManager{
		MaxPositionSize:     maxPositionSize,
		MaxPositionValue:    0, // Will be calculated based on portfolio
		MaxPositionQuantity: 0, // Will be calculated based on price
		MaxPortfolioRisk:    maxPortfolioRisk,
		MaxDrawdown:         maxDrawdown,
		MaxDailyLoss:        maxDailyLoss,
		MaxWeeklyLoss:       maxWeeklyLoss,
		RiskPerTrade:        riskPerTrade,
		MaxRiskPerSymbol:    0.05,                // 5% max risk per symbol
		MaxCorrelation:      0.7,                 // 70% max correlation
		MinDiversification:  3,                   // Minimum 3 different symbols
		MaxVolatility:       0.5,                 // 50% max volatility
		VolatilityLookback:  30,                  // 30 days lookback
		MaxHoldingPeriod:    30 * 24 * time.Hour, // 30 days
		MinHoldingPeriod:    1 * time.Hour,       // 1 hour
		RiskLevel:           riskLevel,
		CreatedAt:           now,
		UpdatedAt:           now,
		IsActive:            true,
	}
}

// Validate performs validation on the risk manager
func (rm *RiskManager) Validate() error {
	if rm.MaxPositionSize < 0 {
		return errors.New("max position size cannot be negative")
	}

	if rm.MaxPortfolioRisk < 0 || rm.MaxPortfolioRisk > 1 {
		return errors.New("max portfolio risk must be between 0 and 1010")
	}

	if rm.MaxDrawdown < 0 || rm.MaxDrawdown > 1 {
		return errors.New("max drawdown must be between 0 and 1")
	}

	if rm.RiskPerTrade < 0 || rm.RiskPerTrade > 1 {
		return errors.New("risk per trade must be between 0 and 1")
	}

	if rm.MaxRiskPerSymbol < 0 || rm.MaxRiskPerSymbol > 1 {
		return errors.New("max risk per symbol must be between 0 and 1")
	}

	if rm.MaxCorrelation < 0 || rm.MaxCorrelation > 1 {
		return errors.New("max correlation must be between 0 and 1")
	}

	if rm.MinDiversification < 1 {
		return errors.New("min diversification must be at least 1")
	}

	if rm.MaxVolatility < 0 {
		return errors.New("max volatility cannot be negative")
	}

	if rm.VolatilityLookback < 1 {
		return errors.New("volatility lookback must be at least 1")
	}

	if !rm.RiskLevel.IsValid() {
		return errors.New("invalid risk level")
	}

	return nil
}

// IsValid checks if the risk level is valid
func (rl RiskLevel) IsValid() bool {
	switch rl {
	case RiskLevelLow, RiskLevelMedium, RiskLevelHigh:
		return true
	default:
		return false
	}
}

// CheckPositionRisk validates if a position meets risk requirements
func (rm *RiskManager) CheckPositionRisk(position *Position, portfolio *Portfolio) error {
	if position == nil {
		return errors.New("position cannot be nil")
	}

	if portfolio == nil {
		return errors.New("portfolio cannot be nil")
	}

	positionValue := position.GetPositionValue()
	portfolioValue := portfolio.Cash // Assuming this is total portfolio value

	// Check position size limit
	if rm.MaxPositionSize > 0 {
		positionSizeRatio := positionValue / portfolioValue
		if positionSizeRatio > rm.MaxPositionSize {
			return fmt.Errorf("position size %.2f%% exceeds maximum %.2f%%",
				positionSizeRatio*100, rm.MaxPositionSize*100)
		}
	}

	// Check position value limit
	if rm.MaxPositionValue > 0 && positionValue > rm.MaxPositionValue {
		return fmt.Errorf("position value %.2f exceeds maximum %.2f",
			positionValue, rm.MaxPositionValue)
	}

	// Check position quantity limit
	if rm.MaxPositionQuantity > 0 && position.Quantity > rm.MaxPositionQuantity {
		return fmt.Errorf("position quantity %d exceeds maximum %d",
			position.Quantity, rm.MaxPositionQuantity)
	}

	return nil
}

// CheckPortfolioRisk validates if portfolio meets risk requirements
func (rm *RiskManager) CheckPortfolioRisk(portfolio *Portfolio, positions []*Position) error {
	if portfolio == nil {
		return errors.New("portfolio cannot be nil")
	}

	totalPortfolioValue := portfolio.Cash
	for _, pos := range positions {
		totalPortfolioValue += pos.GetPositionValue()
	}

	// Check portfolio risk limit
	if rm.MaxPortfolioRisk > 0 {
		// Calculate current portfolio risk (simplified)
		totalRisk := 0.0
		for _, pos := range positions {
			positionRisk := pos.GetPositionValue() / totalPortfolioValue
			totalRisk += positionRisk
		}

		if totalRisk > rm.MaxPortfolioRisk {
			return fmt.Errorf("portfolio risk %.2f%% exceeds maximum %.2f%%",
				totalRisk*100, rm.MaxPortfolioRisk*100)
		}
	}

	// Check diversification
	if rm.MinDiversification > 0 {
		uniqueSymbols := make(map[string]bool)
		for _, pos := range positions {
			uniqueSymbols[pos.Symbol] = true
		}

		if len(uniqueSymbols) < rm.MinDiversification {
			return fmt.Errorf("portfolio has %d unique symbols, minimum required is %d",
				len(uniqueSymbols), rm.MinDiversification)
		}
	}

	return nil
}

// CalculatePositionSize calculates the maximum position size based on risk parameters
func (rm *RiskManager) CalculatePositionSize(portfolio *Portfolio, entryPrice float64, stopLoss float64) (int64, error) {
	if portfolio == nil {
		return 0, errors.New("portfolio cannot be nil")
	}

	if entryPrice <= 0 {
		return 0, errors.New("entry price must be positive")
	}

	if stopLoss <= 0 {
		return 0, errors.New("stop loss must be positive")
	}

	// Calculate risk per share
	riskPerShare := entryPrice - stopLoss
	if riskPerShare <= 0 {
		return 0, errors.New("stop loss must be below entry price")
	}

	// Calculate maximum risk amount
	maxRiskAmount := portfolio.Cash * (rm.RiskPerTrade / 100)

	// Calculate maximum shares based on risk
	maxSharesByRisk := int64(maxRiskAmount / riskPerShare)

	// Calculate maximum shares based on position size limit
	maxSharesBySize := int64((portfolio.Cash * rm.MaxPositionSize) / entryPrice)

	// Return the smaller of the two
	if maxSharesByRisk < maxSharesBySize {
		return maxSharesByRisk, nil
	}
	return maxSharesBySize, nil
}

// UpdateRiskParameters updates risk parameters based on market conditions
func (rm *RiskManager) UpdateRiskParameters(volatility float64, correlation float64) {
	rm.UpdatedAt = time.Now()

	// Adjust risk parameters based on volatility
	if volatility > rm.MaxVolatility {
		// Reduce risk when volatility is high
		rm.MaxPositionSize *= 0.8
		rm.RiskPerTrade *= 0.8
	}

	// Adjust based on correlation
	if correlation > rm.MaxCorrelation {
		// Reduce position sizes when correlation is high
		rm.MaxPositionSize *= 0.9
	}
}

// GetRiskLevel returns the current risk level
func (rm *RiskManager) GetRiskLevel() RiskLevel {
	return rm.RiskLevel
}

// SetRiskLevel updates the risk level and adjusts parameters accordingly
func (rm *RiskManager) SetRiskLevel(level RiskLevel) error {
	if !level.IsValid() {
		return errors.New("invalid risk level")
	}

	rm.RiskLevel = level
	rm.UpdatedAt = time.Now()

	// Recalculate parameters based on new risk level
	newManager := NewRiskManager(level)
	rm.MaxPositionSize = newManager.MaxPositionSize
	rm.MaxPortfolioRisk = newManager.MaxPortfolioRisk
	rm.RiskPerTrade = newManager.RiskPerTrade
	rm.MaxDrawdown = newManager.MaxDrawdown
	rm.MaxDailyLoss = newManager.MaxDailyLoss
	rm.MaxWeeklyLoss = newManager.MaxWeeklyLoss

	return nil
}

// String returns a string representation of the risk manager
func (rm *RiskManager) String() string {
	return fmt.Sprintf("RiskManager{RiskLevel: %s, MaxPositionSize: %.2f%%, MaxPortfolioRisk: %.2f%%, RiskPerTrade: %.2f%%}",
		rm.RiskLevel, rm.MaxPositionSize*100, rm.MaxPortfolioRisk, rm.RiskPerTrade)
}
