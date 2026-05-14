package models

import (
	"errors"
	"math"
	"math/rand/v2"
	"time"
)

// Validation errors for BacktestParameters. The api layer maps these
// to grpc InvalidArgument so the client gets 400 rather than 500.
var (
	ErrBacktestInvalidCapital       = errors.New("invalid backtest capital: must be > 0 and finite")
	ErrBacktestInvalidCommission    = errors.New("invalid backtest commission: must be in [0, 1) and finite")
	ErrBacktestInvalidSlippage      = errors.New("invalid backtest slippage: must be in [0, 1) and finite")
	ErrBacktestInvalidRiskPerTrade  = errors.New("invalid backtest risk per trade: must be in (0, 1] and finite")
)

// Validate enforces the trading-engine's invariants on the parameters.
// Called at the API boundary so a malformed request never reaches the
// engine and never corrupts persisted state.
//
// Why these specific ranges:
//   - Capital must be positive — a zero or negative starting balance is
//     nonsense and trips division-by-zero downstream.
//   - Commission and slippage are fractions of trade value; 1.0 means
//     the broker takes 100% of the trade, also nonsense. Caps below 1
//     so the engine's qty formula stays sane.
//   - RiskPerTrade must be (0, 1]: 0 means "deploy nothing" (engine
//     can't size a trade), > 1 means "deploy more cash than you have"
//     (margin we don't model). The engine clamps values > 1 to 1
//     today; we still reject as a guardrail for new strategies.
//   - All values must be finite (no NaN, no +/-Inf).
func (p BacktestParameters) Validate() error {
	if !isFinitePositive(p.Capital) {
		return ErrBacktestInvalidCapital
	}
	if !isFiniteInRange(p.CommissionPtc, 0, 1, true, false) {
		return ErrBacktestInvalidCommission
	}
	if !isFiniteInRange(p.Slippage, 0, 1, true, false) {
		return ErrBacktestInvalidSlippage
	}
	if !isFiniteInRange(p.RiskPerTrade, 0, 1, false, true) {
		return ErrBacktestInvalidRiskPerTrade
	}
	return nil
}

func isFinitePositive(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0) && f > 0
}

// isFiniteInRange returns true when f is finite and within [min, max]
// with the supplied inclusivity. Inclusivity matters for the engine
// (e.g. commission=0 is fine, commission=1 is not).
func isFiniteInRange(f, min, max float64, minInclusive, maxInclusive bool) bool {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return false
	}
	if minInclusive {
		if f < min {
			return false
		}
	} else if f <= min {
		return false
	}
	if maxInclusive {
		if f > max {
			return false
		}
	} else if f >= max {
		return false
	}
	return true
}

// BacktestParameters holds the configuration used to run a backtest simulation.
type BacktestParameters struct {
	// Capital is the starting portfolio value in quote currency (e.g. USDT).
	Capital float64 `json:"capital"`

	// CommissionPtc is the per-trade commission as a fraction of trade value
	// (e.g. 0.001 = 0.1%). It is applied to both entry and exit orders.
	CommissionPtc float64 `json:"commission_ptc"`

	// Slippage is the simulated price slippage as a fraction of the signal price
	// (e.g. 0.0005 = 0.05%). Buys are filled at price*(1+slippage) and sells at
	// price*(1-slippage). A value of 0 disables slippage modelling.
	Slippage float64 `json:"slippage"`

	// RiskPerTrade is the fraction of current available cash to deploy on each
	// trade (e.g. 0.1 = 10%). A value of 0 or 1 means the full cash balance is
	// deployed (all-in). Values outside (0, 1] are clamped to 1.
	RiskPerTrade float64 `json:"risk_per_trade"`

	// AllowShorts enables short-selling. When false (default), the engine is
	// long-only: SELL while flat is a no-op (interpreted as "close long, but
	// there's nothing to close"). When true, SELL while flat opens a short
	// position.
	AllowShorts bool `json:"allow_shorts"`

	// ReverseOnOpposite controls whether an opposite-direction signal closes
	// the current position AND immediately opens a new one in the opposite
	// direction at the same timestamp ("always-in-market" semantics). When
	// false (default), the engine closes the current position and then sits
	// flat until the next signal. ReverseOnOpposite has no effect when
	// AllowShorts is false (you can't reverse into a short you're not allowed
	// to open) — in that case SELL while long simply closes the long.
	ReverseOnOpposite bool `json:"reverse_on_opposite"`

	// Strategy is the strategy that was used for this backtest.
	Strategy Strategy `json:"strategy"`
}

// CandlestickSelector records the market + time window a backtest was run against.
type CandlestickSelector struct {
	BrokerId    int32  `json:"broker_id"`
	MarketId    int32  `json:"market_id"`
	TimeframeId int32  `json:"timeframe_id"`
	From        *int64 `json:"from,omitempty"`
	To          *int64 `json:"to,omitempty"`
}

// Backtest represents a complete backtest run, including the input data, the
// simulation results (orders and positions), and the computed performance metrics.
// Performance statistics are exposed as methods rather than a flat struct to
// avoid redundancy — they are always derived from the recorded Positions and Cash.
type Backtest struct {
	Id                  int32               `json:"id"`
	UserId              int32               `json:"user_id"`
	Parameters          BacktestParameters  `json:"backtest_parameters"`
	CandlestickSelector CandlestickSelector `json:"candlestick_selector"`
	Signals             []Signal            `json:"signals"`
	Orders              []Order             `json:"orders"`
	Positions           []Position          `json:"positions"`
	Candlesticks        []CandleStick       `json:"candlesticks"`
	Cash                float64             `json:"cash"`
	CreatedAt           time.Time           `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration.
// The initial cash balance is set to BacktestParameters.Capital.
func NewBacktest(backtestParameters BacktestParameters) *Backtest {
	return &Backtest{
		Id:           rand.Int32(),
		Signals:      make([]Signal, 0),
		Orders:       make([]Order, 0),
		Positions:    make([]Position, 0),
		Candlesticks: make([]CandleStick, 0),
		Parameters:   backtestParameters,
		Cash:         backtestParameters.Capital,
		CreatedAt:    time.Now().UTC(),
	}
}

// BacktestMetrics holds pre-computed performance statistics for a backtest run.
type BacktestMetrics struct {
	TotalTrades   int     `json:"total_trades"`
	WinningTrades int     `json:"winning_trades"`
	LosingTrades  int     `json:"losing_trades"`
	WinRate       float64 `json:"win_rate"`
	TotalPnL      float64 `json:"total_pnl"`
	TotalReturn   float64 `json:"total_return"`
	AvgTradePnL   float64 `json:"avg_trade_pnl"`
	ProfitFactor  float64 `json:"profit_factor"`
	LargestWin    float64 `json:"largest_win"`
	LargestLoss   float64 `json:"largest_loss"`
	MaxDrawdown   float64 `json:"max_drawdown"`
}

// Metrics computes and returns all performance statistics for this backtest.
func (b *Backtest) Metrics() BacktestMetrics {
	return BacktestMetrics{
		TotalTrades:   b.TotalTrades(),
		WinningTrades: b.WinningTrades(),
		LosingTrades:  b.LosingTrades(),
		WinRate:       b.WinRate(),
		TotalPnL:      b.TotalPnL(),
		TotalReturn:   b.TotalReturn(),
		AvgTradePnL:   b.AvgTradePnL(),
		ProfitFactor:  b.ProfitFactor(),
		LargestWin:    b.LargestWin(),
		LargestLoss:   b.LargestLoss(),
		MaxDrawdown:   b.MaxDrawdown(),
	}
}

// ClosedPositions returns the subset of positions that have been fully closed
// (i.e. have a non-nil ExitOrder and ClosedAt). Open/unrealized positions are
// excluded from all trade-level statistics.
func (b *Backtest) ClosedPositions() []Position {
	closed := make([]Position, 0, len(b.Positions))
	for _, p := range b.Positions {
		if p.IsClosed() {
			closed = append(closed, p)
		}
	}
	return closed
}

// TotalTrades returns the number of fully closed round-trip positions.
func (b *Backtest) TotalTrades() int {
	return len(b.ClosedPositions())
}

// WinningTrades returns the count of closed positions with PnL > 0.
func (b *Backtest) WinningTrades() int {
	count := 0
	for _, p := range b.ClosedPositions() {
		if p.PnL > 0 {
			count++
		}
	}
	return count
}

// LosingTrades returns the count of closed positions with PnL <= 0.
func (b *Backtest) LosingTrades() int {
	count := 0
	for _, p := range b.ClosedPositions() {
		if p.PnL <= 0 {
			count++
		}
	}
	return count
}

// WinRate returns the percentage of closed trades that were profitable (0–100).
// Returns 0 when there are no closed trades.
func (b *Backtest) WinRate() float64 {
	total := b.TotalTrades()
	if total == 0 {
		return 0
	}
	return float64(b.WinningTrades()) / float64(total) * 100
}

// TotalPnL returns the net realized profit or loss: Cash − InitialCapital.
// Unrealized P&L from open positions is not included.
func (b *Backtest) TotalPnL() float64 {
	return b.Cash - b.Parameters.Capital
}

// TotalReturn returns the percentage return over the simulation period:
// (Cash − InitialCapital) / InitialCapital × 100.
// Returns 0 when the initial capital is zero.
func (b *Backtest) TotalReturn() float64 {
	if b.Parameters.Capital == 0 {
		return 0
	}
	return b.TotalPnL() / b.Parameters.Capital * 100
}

// AvgTradePnL returns the mean profit/loss per closed trade in quote currency.
// Returns 0 when there are no closed trades.
func (b *Backtest) AvgTradePnL() float64 {
	closed := b.ClosedPositions()
	if len(closed) == 0 {
		return 0
	}
	total := 0.0
	for _, p := range closed {
		total += p.PnL
	}
	return total / float64(len(closed))
}

// ProfitFactor returns the ratio of gross profits to gross losses across all
// closed trades. A value > 1 means the strategy was net profitable overall.
// Returns 0 when there are no losing trades (avoids division by zero).
func (b *Backtest) ProfitFactor() float64 {
	grossProfit, grossLoss := 0.0, 0.0
	for _, p := range b.ClosedPositions() {
		if p.PnL > 0 {
			grossProfit += p.PnL
		} else {
			grossLoss += -p.PnL
		}
	}
	if grossLoss == 0 {
		return 0
	}
	return grossProfit / grossLoss
}

// LargestWin returns the single largest profit across all closed trades.
// Returns 0 when there are no winning trades.
func (b *Backtest) LargestWin() float64 {
	largest := 0.0
	for _, p := range b.ClosedPositions() {
		if p.PnL > largest {
			largest = p.PnL
		}
	}
	return largest
}

// LargestLoss returns the single largest loss across all closed trades as a
// negative value. Returns 0 when there are no losing trades.
func (b *Backtest) LargestLoss() float64 {
	largest := 0.0
	for _, p := range b.ClosedPositions() {
		if p.PnL < largest {
			largest = p.PnL
		}
	}
	return largest
}

// MaxDrawdown returns the maximum peak-to-trough equity drawdown as a
// percentage of the peak equity, computed over the closed-position equity curve.
//
// The curve starts at Parameters.Capital. After each closed trade the equity is
// updated by adding its PnL. Drawdown at each step is:
//
//	drawdown = (peak − equity) / peak × 100
//
// Returns 0 when the equity never fell below any prior peak.
func (b *Backtest) MaxDrawdown() float64 {
	equity := b.Parameters.Capital
	peak := equity
	maxDD := 0.0

	for _, p := range b.ClosedPositions() {
		equity += p.PnL
		if equity > peak {
			peak = equity
		}
		if peak > 0 {
			dd := (peak - equity) / peak * 100
			if dd > maxDD {
				maxDD = dd
			}
		}
	}
	return maxDD
}
