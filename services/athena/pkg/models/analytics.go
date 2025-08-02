package models

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

// Analytics provides comprehensive performance analysis and statistical metrics
// for trading strategies, portfolios, or individual symbols. This struct captures
// a wide range of performance indicators, risk metrics, and behavioral statistics
// to enable thorough evaluation of trading performance over specified time periods.
type Analytics struct {
	// === Basic metrics ===
	// Fundamental performance and trade statistics

	// TotalReturn is the overall percentage return for the analyzed period.
	// Calculated as: ((Final Value - Initial Value) / Initial Value) * 100
	// Positive values indicate profit, negative values indicate loss.
	// Example: 15.5 means 15.5% total return.
	TotalReturn float64 `json:"total_return"`

	// WinRate is the percentage of trades that were profitable.
	// Calculated as: (WinningTrades / TotalTrades) * 100
	// Range: 0-100. Higher values indicate more consistent profitability.
	// Example: 65.0 means 65% of trades were winners.
	WinRate float64 `json:"win_rate"`

	// TotalTrades is the total number of completed trades in the analysis period.
	// Includes both winning and losing trades. Used as denominator for rate calculations.
	TotalTrades int `json:"total_trades"`

	// WinningTrades is the number of trades that resulted in profit.
	// Must be less than or equal to TotalTrades.
	// Used to calculate win rate and other performance metrics.
	WinningTrades int `json:"winning_trades"`

	// LosingTrades is the number of trades that resulted in loss.
	// Must be less than or equal to TotalTrades.
	// Should satisfy: WinningTrades + LosingTrades <= TotalTrades (breakeven trades possible).
	LosingTrades int `json:"losing_trades"`

	// AvgWin is the average profit per winning trade.
	// Calculated as: Sum(Winning Trade PnL) / WinningTrades
	// Always positive. Used to assess typical winning trade size.
	AvgWin float64 `json:"avg_win"`

	// AvgLoss is the average loss per losing trade.
	// Calculated as: Sum(Losing Trade PnL) / LosingTrades
	// Always negative. Used to assess typical losing trade size.
	AvgLoss float64 `json:"avg_loss"`

	// LargestWin is the single most profitable trade in the period.
	// Always positive. Represents the best individual trade performance.
	// Used to identify outlier performance and assess strategy consistency.
	LargestWin float64 `json:"largest_win"`

	// LargestLoss is the single most losing trade in the period.
	// Always negative. Represents the worst individual trade performance.
	// Critical for risk assessment and maximum loss evaluation.
	LargestLoss float64 `json:"largest_loss"`

	// === Risk-adjusted metrics ===
	// Advanced statistical measures that account for risk in performance evaluation

	// SharpeRatio measures risk-adjusted returns relative to volatility.
	// Calculated as: (Return - Risk-Free Rate) / Standard Deviation of Returns
	// Higher values indicate better risk-adjusted performance.
	// Typical range: -3.0 to +3.0, with >1.0 considered good, >2.0 excellent.
	SharpeRatio float64 `json:"sharpe_ratio"`

	// SortinoRatio measures risk-adjusted returns relative to downside volatility.
	// Similar to Sharpe ratio but only considers negative volatility (downside deviation).
	// Generally higher than Sharpe ratio as it ignores upside volatility.
	// Preferred by many traders as it focuses on harmful volatility.
	SortinoRatio float64 `json:"sortino_ratio"`

	// CalmarRatio measures risk-adjusted returns relative to maximum drawdown.
	// Calculated as: Annual Return / Absolute Maximum Drawdown
	// Higher values indicate better return per unit of worst-case risk.
	// Useful for assessing strategies with different drawdown characteristics.
	CalmarRatio float64 `json:"calmar_ratio"`

	// MaxDrawdown represents the maximum peak-to-trough decline experienced.
	// Always negative or zero. Expressed as percentage.
	// Example: -15.5 means the worst decline was 15.5% from peak.
	// Critical metric for risk assessment and capital requirements.
	MaxDrawdown float64 `json:"max_drawdown"`

	// CurrentDrawdown is the current decline from the most recent peak.
	// Always negative or zero. Shows current risk exposure.
	// Used for real-time risk monitoring and position management.
	CurrentDrawdown float64 `json:"current_drawdown"`

	// Volatility is the standard deviation of returns, typically annualized.
	// Expressed as decimal (e.g., 0.20 = 20% annual volatility).
	// Higher values indicate more variable returns and higher risk.
	// Used in Sharpe ratio calculation and risk assessment.
	Volatility float64 `json:"volatility"`

	// DownsideDeviation is the standard deviation of negative returns only.
	// Used in Sortino ratio calculation. Focuses on harmful volatility.
	// Generally lower than overall volatility as it excludes upside moves.
	DownsideDeviation float64 `json:"downside_deviation"`

	// === Profit factor and expectancy ===
	// Metrics that assess the mathematical edge and expected profitability

	// ProfitFactor is the ratio of gross profits to gross losses.
	// Calculated as: Total Winning Trade PnL / Absolute(Total Losing Trade PnL)
	// Values >1.0 indicate profitable strategy, >2.0 is considered strong.
	// Example: 1.5 means $1.50 profit for every $1.00 loss.
	ProfitFactor float64 `json:"profit_factor"`

	// Expectancy is the expected profit per trade.
	// Calculated as: (WinRate * AvgWin) + ((1 - WinRate) * AvgLoss)
	// Positive values indicate profitable strategy in the long run.
	// Represents the mathematical edge per trade.
	Expectancy float64 `json:"expectancy"`

	// RiskRewardRatio is the average ratio of wins to losses.
	// Calculated as: Absolute(AvgWin) / Absolute(AvgLoss)
	// Higher values indicate larger average wins relative to losses.
	// Example: 2.0 means average wins are twice the size of average losses.
	RiskRewardRatio float64 `json:"risk_reward_ratio"`

	// === Time-based metrics ===
	// Performance statistics related to time periods and holding duration

	// AvgHoldingPeriod is the average time positions are held.
	// Calculated across all completed trades. Useful for understanding
	// strategy time horizon and turnover characteristics.
	AvgHoldingPeriod time.Duration `json:"avg_holding_period"`

	// BestMonth is the highest monthly return achieved.
	// Always positive. Represents the best single month performance.
	// Used to assess peak performance potential.
	BestMonth float64 `json:"best_month"`

	// WorstMonth is the lowest monthly return experienced.
	// Always negative. Represents the worst single month performance.
	// Critical for understanding monthly risk exposure.
	WorstMonth float64 `json:"worst_month"`

	// ProfitableMonths is the number of months with positive returns.
	// Must be less than or equal to TotalMonths.
	// Used to calculate monthly win rate: ProfitableMonths / TotalMonths.
	ProfitableMonths int `json:"profitable_months"`

	// TotalMonths is the total number of months in the analysis period.
	// Used as denominator for monthly statistics and consistency metrics.
	TotalMonths int `json:"total_months"`

	// === Consecutive metrics ===
	// Statistics about winning and losing streaks

	// MaxConsecutiveWins is the longest streak of consecutive winning trades.
	// Indicates the best run of successful trades.
	// Higher values may indicate periods of strong market alignment.
	MaxConsecutiveWins int `json:"max_consecutive_wins"`

	// MaxConsecutiveLosses is the longest streak of consecutive losing trades.
	// Indicates the worst run of unsuccessful trades.
	// Important for psychological and risk management considerations.
	MaxConsecutiveLosses int `json:"max_consecutive_losses"`

	// CurrentStreak is the current consecutive wins (positive) or losses (negative).
	// Positive values indicate current winning streak.
	// Negative values indicate current losing streak.
	// Zero indicates the last trade broke a streak.
	CurrentStreak int `json:"current_streak"`

	// === Time period context ===
	// Defines the scope and timeframe of the analysis

	// StartDate is the beginning of the analysis period.
	// All trades and performance calculations are from this date forward.
	StartDate time.Time `json:"start_date"`

	// EndDate is the end of the analysis period.
	// All trades and performance calculations are up to this date.
	// For ongoing analysis, this may be the current date.
	EndDate time.Time `json:"end_date"`

	// Period describes the aggregation level for the analysis.
	// Valid values: "daily", "weekly", "monthly", "yearly", "all"
	// Determines how returns are calculated and time-based metrics are computed.
	Period string `json:"period"`

	// === Metadata ===
	// Context information for the analysis scope

	// StrategyID optionally identifies the specific strategy being analyzed.
	// When present, analytics are specific to that strategy's performance.
	// Omitted for portfolio-wide or cross-strategy analysis.
	StrategyID string `json:"strategy_id,omitempty"`

	// Symbol optionally identifies the specific instrument being analyzed.
	// When present, analytics are specific to trades in that symbol.
	// Omitted for portfolio-wide or multi-symbol analysis.
	Symbol string `json:"symbol,omitempty"`

	// CreatedAt is the timestamp when this analysis was first generated.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp when this analysis was last recalculated.
	// Updated whenever new trade data affects the metrics or time period changes.
	UpdatedAt time.Time `json:"updated_at"`
}

// NewAnalytics creates a new Analytics struct with default values
func NewAnalytics(strategyID, symbol string, startDate, endDate time.Time) *Analytics {
	now := time.Now()
	return &Analytics{
		TotalReturn:          0,
		WinRate:              0,
		TotalTrades:          0,
		WinningTrades:        0,
		LosingTrades:         0,
		AvgWin:               0,
		AvgLoss:              0,
		LargestWin:           0,
		LargestLoss:          0,
		SharpeRatio:          0,
		SortinoRatio:         0,
		CalmarRatio:          0,
		MaxDrawdown:          0,
		CurrentDrawdown:      0,
		Volatility:           0,
		DownsideDeviation:    0,
		ProfitFactor:         0,
		Expectancy:           0,
		RiskRewardRatio:      0,
		AvgHoldingPeriod:     0,
		BestMonth:            0,
		WorstMonth:           0,
		ProfitableMonths:     0,
		TotalMonths:          0,
		MaxConsecutiveWins:   0,
		MaxConsecutiveLosses: 0,
		CurrentStreak:        0,
		StartDate:            startDate,
		EndDate:              endDate,
		Period:               "all",
		StrategyID:           strategyID,
		Symbol:               symbol,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
}

// CalculateAnalytics calculates comprehensive performance metrics from a list of trades
func CalculateAnalytics(trades []*Trade, riskFreeRate float64) (*Analytics, error) {
	if len(trades) == 0 {
		return nil, errors.New("no trades provided for performance calculation")
	}

	// Sort trades by timestamp
	sort.Slice(trades, func(i, j int) bool {
		return trades[i].Timestamp.Before(trades[j].Timestamp)
	})

	startDate := trades[0].Timestamp
	endDate := trades[len(trades)-1].Timestamp
	strategyID := trades[0].StrategyID
	symbol := trades[0].Symbol

	perf := NewAnalytics(strategyID, symbol, startDate, endDate)

	// Calculate basic metrics
	perf.calculateBasicMetrics(trades)

	// Calculate risk-adjusted metrics
	perf.calculateRiskAdjustedMetrics(trades, riskFreeRate)

	// Calculate time-based metrics
	perf.calculateTimeBasedMetrics(trades)

	// Calculate consecutive metrics
	perf.calculateConsecutiveMetrics(trades)

	perf.UpdatedAt = time.Now()
	return perf, nil
}

// calculateBasicMetrics calculates basic trading performance metrics
func (p *Analytics) calculateBasicMetrics(trades []*Trade) {
	var totalPnL, totalWins, totalLosses float64
	var wins, losses []float64
	var holdingPeriods []time.Duration

	for _, trade := range trades {
		pnl := trade.PnL
		totalPnL += pnl

		if pnl > 0 {
			p.WinningTrades++
			totalWins += pnl
			wins = append(wins, pnl)
			if pnl > p.LargestWin {
				p.LargestWin = pnl
			}
		} else if pnl < 0 {
			p.LosingTrades++
			totalLosses += math.Abs(pnl)
			losses = append(losses, math.Abs(pnl))
			if math.Abs(pnl) > p.LargestLoss {
				p.LargestLoss = math.Abs(pnl)
			}
		}

		// Calculate holding period if we have position data
		if !trade.CreatedAt.IsZero() && !trade.UpdatedAt.IsZero() {
			holdingPeriods = append(holdingPeriods, trade.UpdatedAt.Sub(trade.CreatedAt))
		}
	}

	p.TotalTrades = len(trades)
	p.TotalReturn = totalPnL

	if p.TotalTrades > 0 {
		p.WinRate = float64(p.WinningTrades) / float64(p.TotalTrades)
	}

	if p.WinningTrades > 0 {
		p.AvgWin = totalWins / float64(p.WinningTrades)
	}

	if p.LosingTrades > 0 {
		p.AvgLoss = totalLosses / float64(p.LosingTrades)
	}

	// Calculate profit factor and expectancy
	if totalLosses > 0 {
		p.ProfitFactor = totalWins / totalLosses
	}

	if p.TotalTrades > 0 {
		p.Expectancy = (p.AvgWin * p.WinRate) - (p.AvgLoss * (1 - p.WinRate))
	}

	// Calculate risk-reward ratio
	if p.AvgLoss > 0 {
		p.RiskRewardRatio = p.AvgWin / p.AvgLoss
	}

	// Calculate average holding period
	if len(holdingPeriods) > 0 {
		var totalDuration time.Duration
		for _, duration := range holdingPeriods {
			totalDuration += duration
		}
		p.AvgHoldingPeriod = totalDuration / time.Duration(len(holdingPeriods))
	}
}

// calculateRiskAdjustedMetrics calculates risk-adjusted performance metrics
func (p *Analytics) calculateRiskAdjustedMetrics(trades []*Trade, riskFreeRate float64) {
	if len(trades) < 2 {
		return
	}

	// Calculate returns and drawdowns
	var returns []float64
	var cumulativeReturns []float64
	var peak float64
	var drawdowns []float64

	cumulative := 0.0
	for _, trade := range trades {
		_return := trade.PnL
		returns = append(returns, _return)
		cumulative += _return
		cumulativeReturns = append(cumulativeReturns, cumulative)

		if cumulative > peak {
			peak = cumulative
		}

		drawdown := (peak - cumulative) / peak
		if peak > 0 {
			drawdowns = append(drawdowns, drawdown)
			if drawdown > p.MaxDrawdown {
				p.MaxDrawdown = drawdown
			}
		}
	}

	// Calculate current drawdown
	if len(cumulativeReturns) > 0 {
		currentValue := cumulativeReturns[len(cumulativeReturns)-1]
		if peak > 0 {
			p.CurrentDrawdown = (peak - currentValue) / peak
		}
	}

	// Calculate volatility
	p.Volatility = calculateStandardDeviation(returns)

	// Calculate downside deviation
	var downsideReturns []float64
	for _, _return := range returns {
		if _return < 0 {
			downsideReturns = append(downsideReturns, _return)
		}
	}
	p.DownsideDeviation = calculateStandardDeviation(downsideReturns)

	// Calculate Sharpe Ratio
	if p.Volatility > 0 {
		avgReturn := p.TotalReturn / float64(len(returns))
		p.SharpeRatio = (avgReturn - riskFreeRate) / p.Volatility
	}

	// Calculate Sortino Ratio
	if p.DownsideDeviation > 0 {
		avgReturn := p.TotalReturn / float64(len(returns))
		p.SortinoRatio = (avgReturn - riskFreeRate) / p.DownsideDeviation
	}

	// Calculate Calmar Ratio
	if p.MaxDrawdown > 0 {
		avgReturn := p.TotalReturn / float64(len(returns))
		p.CalmarRatio = avgReturn / p.MaxDrawdown
	}
}

// calculateTimeBasedMetrics calculates time-based performance metrics
func (p *Analytics) calculateTimeBasedMetrics(trades []*Trade) {
	if len(trades) == 0 {
		return
	}

	// Group trades by month
	monthlyPnL := make(map[string]float64)
	for _, trade := range trades {
		monthKey := trade.Timestamp.Format("2006-01")
		monthlyPnL[monthKey] += trade.PnL
	}

	// Calculate monthly statistics
	var monthlyReturns []float64
	for _, pnl := range monthlyPnL {
		monthlyReturns = append(monthlyReturns, pnl)
		if pnl > 0 {
			p.ProfitableMonths++
		}
	}

	p.TotalMonths = len(monthlyPnL)

	if len(monthlyReturns) > 0 {
		sort.Float64s(monthlyReturns)
		p.BestMonth = monthlyReturns[len(monthlyReturns)-1]
		p.WorstMonth = monthlyReturns[0]
	}
}

// calculateConsecutiveMetrics calculates consecutive win/loss metrics
func (p *Analytics) calculateConsecutiveMetrics(trades []*Trade) {
	var currentStreak, maxWins, maxLosses int
	var isWinning bool

	for i, trade := range trades {
		isWin := trade.PnL > 0

		if i == 0 {
			isWinning = isWin
			currentStreak = 1
		} else if isWin == isWinning {
			currentStreak++
		} else {
			// Streak ended, update max counters
			if isWinning && currentStreak > maxWins {
				maxWins = currentStreak
			} else if !isWinning && currentStreak > maxLosses {
				maxLosses = currentStreak
			}

			// Start new streak
			isWinning = isWin
			currentStreak = 1
		}
	}

	// Handle the last streak
	if isWinning && currentStreak > maxWins {
		maxWins = currentStreak
	} else if !isWinning && currentStreak > maxLosses {
		maxLosses = currentStreak
	}

	p.MaxConsecutiveWins = maxWins
	p.MaxConsecutiveLosses = maxLosses
	p.CurrentStreak = currentStreak
}

// calculateStandardDeviation calculates the standard deviation of a slice of values
func calculateStandardDeviation(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}

	// Calculate mean
	var sum float64
	for _, value := range values {
		sum += value
	}
	mean := sum / float64(len(values))

	// Calculate variance
	var variance float64
	for _, value := range values {
		variance += math.Pow(value-mean, 2)
	}
	variance /= float64(len(values))

	return math.Sqrt(variance)
}

// Validate performs validation on the performance metrics
func (p *Analytics) Validate() error {
	if p.TotalTrades < 0 {
		return errors.New("total trades cannot be negative")
	}

	if p.WinningTrades < 0 {
		return errors.New("winning trades cannot be negative")
	}

	if p.LosingTrades < 0 {
		return errors.New("losing trades cannot be negative")
	}

	if p.WinningTrades+p.LosingTrades > p.TotalTrades {
		return errors.New("winning and losing trades sum cannot exceed total trades")
	}

	if p.WinRate < 0 || p.WinRate > 1 {
		return errors.New("win rate must be between 0 and 1")
	}

	if p.MaxDrawdown < 0 || p.MaxDrawdown > 1 {
		return errors.New("max drawdown must be between 0 and 1")
	}

	if p.CurrentDrawdown < 0 || p.CurrentDrawdown > 1 {
		return errors.New("current drawdown must be between 0 and 1")
	}

	return nil
}

// GetAnalyticsSummary returns a summary string of the performance
func (p *Analytics) GetAnalyticsSummary() string {
	return fmt.Sprintf(
		"Analytics Summary:\n"+
			"Total Return: %.2f%%\n"+
			"Win Rate: %.2f%%\n"+
			"Total Trades: %d\n"+
			"Sharpe Ratio: %.2f\n"+
			"Max Drawdown: %.2f%%\n"+
			"Profit Factor: %.2f",
		p.TotalReturn*100,
		p.WinRate*100,
		p.TotalTrades,
		p.SharpeRatio,
		p.MaxDrawdown*100,
		p.ProfitFactor,
	)
}

// IsProfitable returns true if the strategy is profitable
func (p *Analytics) IsProfitable() bool {
	return p.TotalReturn > 0
}

// GetRiskAdjustedReturn returns the risk-adjusted return based on volatility
func (p *Analytics) GetRiskAdjustedReturn() float64 {
	if p.Volatility > 0 {
		return p.TotalReturn / p.Volatility
	}
	return 0
}

// String returns a string representation of the performance
func (p *Analytics) String() string {
	return fmt.Sprintf(
		"Analytics{TotalReturn:%.2f, WinRate:%.2f, Trades:%d, Sharpe:%.2f}",
		p.TotalReturn, p.WinRate, p.TotalTrades, p.SharpeRatio,
	)
}
