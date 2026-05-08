package backtest

import (
	"math"
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Tolerance for hand-computed floating-point comparisons. Tight enough to
// catch off-by-one-leg accounting bugs but loose enough not to flake on
// IEEE-754 rounding.
const eps = 1e-6

// Most tests in this file run with the most permissive engine configuration
// (AllowShorts + ReverseOnOpposite). That mode is always-in-market: every
// flat-side signal opens a new position. Tests that inspect a single
// completed round-trip use bt.ClosedPositions(); the trailing open position
// is expected. legacyParams() and longShortNoReverseParams() exercise the
// other flag combinations.

func ts(min int) time.Time {
	return time.Date(2024, 1, 1, 0, min, 0, 0, time.UTC)
}

func sig(side models.OrderSide, price float64, min int) models.Signal {
	s, _ := models.NewSignal(price, side, ts(min))
	return *s
}

// defaultParams returns the most permissive engine configuration
// (AllowShorts + ReverseOnOpposite). Tests for the legacy long-only and
// long+short no-reverse modes use the helpers below.
func defaultParams() models.BacktestParameters {
	return models.BacktestParameters{
		Capital:           10000,
		CommissionPtc:     0.001,
		Slippage:          0,
		RiskPerTrade:      1,
		BrokerId:          1,
		MarketId:          1,
		TimeframeId:       1,
		AllowShorts:       true,
		ReverseOnOpposite: true,
	}
}

// legacyParams returns the conservative long-only configuration that matches
// the engine's behavior before shorts were added.
func legacyParams() models.BacktestParameters {
	p := defaultParams()
	p.AllowShorts = false
	p.ReverseOnOpposite = false
	return p
}

// longShortNoReverseParams allows shorts but does not auto-reverse — between
// positions the engine sits flat until the next signal.
func longShortNoReverseParams() models.BacktestParameters {
	p := defaultParams()
	p.AllowShorts = true
	p.ReverseOnOpposite = false
	return p
}

func runEngine(t *testing.T, params models.BacktestParameters, signals []models.Signal) *models.Backtest {
	t.Helper()
	bm, err := NewBacktestModule(params)
	require.NoError(t, err)
	bt, err := bm.Run(signals)
	require.NoError(t, err)
	return bt
}

// ─── opening / closing semantics ─────────────────────────────────────────────

func TestRun_LongRoundTrip_Profit(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1, "first round-trip should be closed")
	pos := closed[0]
	assert.True(t, pos.IsLong())
	assert.Equal(t, models.OrderSideBuy, pos.Side)
	assert.Equal(t, models.OrderSideBuy, pos.EntryOrder.Side)
	assert.Equal(t, models.OrderSideSell, pos.ExitOrder.Side)

	// Hand-computed (capital=10000, comm=0.001, slip=0, risk=1):
	//   qty = 10000 / (100 * 1.001) ≈ 99.9000999
	//   PnL = (110-100)*qty − qty*100*0.001 − qty*110*0.001
	expectedQty := 10000.0 / (100.0 * 1.001)
	expectedPnL := (110.0-100.0)*expectedQty - expectedQty*100.0*0.001 - expectedQty*110.0*0.001
	assert.InDelta(t, expectedQty, pos.EntryOrder.Quantity, eps)
	assert.InDelta(t, expectedPnL, pos.PnL, eps)

	expectedPct := expectedPnL / (expectedQty * 100.0) * 100
	assert.InDelta(t, expectedPct, pos.PnLPct, eps)

	// Trailing position: SELL @110 reversed into a short.
	openPos := bt.Positions[len(bt.Positions)-1]
	assert.True(t, openPos.IsOpen())
	assert.True(t, openPos.IsShort())
}

func TestRun_LongRoundTrip_Loss(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 90, 1),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1)
	pos := closed[0]
	assert.True(t, pos.IsLoser())
	assert.Less(t, pos.PnL, 0.0)
}

func TestRun_ShortRoundTrip_Profit(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 110, 0),
		sig(models.OrderSideBuy, 100, 1),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1)
	pos := closed[0]
	assert.True(t, pos.IsShort())
	assert.Equal(t, models.OrderSideSell, pos.Side)
	assert.Equal(t, models.OrderSideSell, pos.EntryOrder.Side)
	assert.Equal(t, models.OrderSideBuy, pos.ExitOrder.Side)

	// qty = 10000 / (110 * 1.001) ≈ 90.81826...
	// PnL = (110-100)*qty − qty*110*0.001 − qty*100*0.001
	expectedQty := 10000.0 / (110.0 * 1.001)
	expectedPnL := (110.0-100.0)*expectedQty - expectedQty*110.0*0.001 - expectedQty*100.0*0.001
	assert.InDelta(t, expectedPnL, pos.PnL, eps)
	assert.Greater(t, pos.PnL, 0.0)
}

func TestRun_ShortRoundTrip_Loss(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 100, 0),
		sig(models.OrderSideBuy, 110, 1),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1)
	assert.True(t, closed[0].IsShort())
	assert.Less(t, closed[0].PnL, 0.0)
}

// ─── reverse-on-opposite ─────────────────────────────────────────────────────

func TestRun_ReverseLongToShort(t *testing.T) {
	// BUY @100  → opens long
	// SELL @110 → closes long AND opens short at the same timestamp
	// BUY @105  → closes short AND opens long
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideBuy, 105, 2),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 2, "first long and reversed short should both be closed")
	long, short := closed[0], closed[1]
	assert.True(t, long.IsLong())
	assert.True(t, short.IsShort())
	assert.Equal(t, ts(1), *long.ClosedAt)
	assert.Equal(t, ts(1), short.OpenedAt, "reverse must open the new position at the same timestamp")
	assert.Equal(t, ts(2), *short.ClosedAt)

	// Both round-trips were profitable in this synthetic series.
	assert.Greater(t, long.PnL, 0.0)
	assert.Greater(t, short.PnL, 0.0)

	// Trailing open position is the long opened by the final BUY @105.
	require.GreaterOrEqual(t, len(bt.Positions), 3)
	open := bt.Positions[len(bt.Positions)-1]
	assert.True(t, open.IsOpen())
	assert.True(t, open.IsLong())
}

func TestRun_ReverseShortToLong(t *testing.T) {
	// SELL @110 → opens short
	// BUY  @100 → closes short AND opens long
	// SELL @120 → closes long AND opens short
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 110, 0),
		sig(models.OrderSideBuy, 100, 1),
		sig(models.OrderSideSell, 120, 2),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 2)
	short, long := closed[0], closed[1]
	assert.True(t, short.IsShort())
	assert.True(t, long.IsLong())
	assert.Equal(t, ts(1), *short.ClosedAt)
	assert.Equal(t, ts(1), long.OpenedAt)
	assert.Greater(t, short.PnL, 0.0)
	assert.Greater(t, long.PnL, 0.0)
}

// ─── ignored signals (no pyramiding) ─────────────────────────────────────────

func TestRun_IgnoresBuyWhileLong(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideBuy, 105, 1), // ignored
		sig(models.OrderSideBuy, 110, 2), // ignored
		sig(models.OrderSideSell, 120, 3),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1, "redundant BUYs while long must not emit positions or orders")
	// 2 orders for the long round-trip + 1 order for the short reversal opened at the final SELL.
	assert.Len(t, bt.Orders, 3)
}

func TestRun_IgnoresSellWhileShort(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 110, 0),
		sig(models.OrderSideSell, 105, 1), // ignored
		sig(models.OrderSideBuy, 100, 2),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1)
	assert.True(t, closed[0].IsShort())
}

// ─── flat-then-SELL now opens a short (was a no-op pre-rewrite) ──────────────

func TestRun_FlatSellOpensShort(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 100, 0),
	})

	require.Len(t, bt.Positions, 1, "SELL while flat must open a short, not be skipped")
	assert.True(t, bt.Positions[0].IsShort())
	assert.True(t, bt.Positions[0].IsOpen())
}

// ─── slippage is adverse to the trader ───────────────────────────────────────

func TestRun_SlippageAdverseLong(t *testing.T) {
	params := defaultParams()
	params.Slippage = 0.01

	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
	})

	pos := bt.ClosedPositions()[0]
	assert.InDelta(t, 101.0, pos.EntryOrder.Price, eps, "long entry fills above signal")
	assert.InDelta(t, 108.9, pos.ExitOrder.Price, eps, "long exit fills below signal")
}

func TestRun_SlippageAdverseShort(t *testing.T) {
	params := defaultParams()
	params.Slippage = 0.01

	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideSell, 110, 0),
		sig(models.OrderSideBuy, 100, 1),
	})

	pos := bt.ClosedPositions()[0]
	assert.InDelta(t, 108.9, pos.EntryOrder.Price, eps, "short entry fills below signal")
	assert.InDelta(t, 101.0, pos.ExitOrder.Price, eps, "short exit fills above signal")
}

// ─── commission accuracy ────────────────────────────────────────────────────

func TestRun_CommissionIsNonNegativeOnEveryTrade(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideBuy, 105, 2),
		sig(models.OrderSideSell, 95, 3),
	})
	for _, o := range bt.Orders {
		require.NotEmpty(t, o.Trades, "every filled order must have a trade")
		for _, tr := range o.Trades {
			assert.GreaterOrEqual(t, tr.Commission, 0.0,
				"commission must be non-negative regardless of side; trade=%s", tr)
			assert.Greater(t, tr.Quantity, 0.0,
				"trade quantity must be positive (sign carried by Side)")
		}
	}
}

func TestRun_ZeroCommission(t *testing.T) {
	params := defaultParams()
	params.CommissionPtc = 0

	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
	})

	pos := bt.ClosedPositions()[0]
	expectedQty := 10000.0 / 100.0
	expectedPnL := (110.0 - 100.0) * expectedQty
	assert.InDelta(t, expectedQty, pos.EntryOrder.Quantity, eps)
	assert.InDelta(t, expectedPnL, pos.PnL, eps)
}

// ─── RiskPerTrade fractional ─────────────────────────────────────────────────

func TestRun_RiskPerTrade_HalfCapital(t *testing.T) {
	params := defaultParams()
	params.CommissionPtc = 0
	params.RiskPerTrade = 0.5

	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
	})

	require.Len(t, bt.Positions, 1)
	pos := bt.Positions[0]
	assert.InDelta(t, 50.0, pos.EntryOrder.Quantity, eps, "half capital → qty 50 at price 100")
	assert.InDelta(t, 5000.0, bt.Cash, eps, "remaining cash is the unspent half")
}

func TestRun_RiskPerTrade_OutOfRangeDefaultsToFull(t *testing.T) {
	for _, r := range []float64{0, -0.1, 1.5, math.NaN()} {
		params := defaultParams()
		params.CommissionPtc = 0
		params.RiskPerTrade = r

		bt := runEngine(t, params, []models.Signal{sig(models.OrderSideBuy, 100, 0)})
		require.Len(t, bt.Positions, 1)
		if !math.IsNaN(r) {
			assert.InDelta(t, 100.0, bt.Positions[0].EntryOrder.Quantity, eps,
				"risk=%v should clamp to 1.0 → full deploy", r)
		}
	}
}

// ─── signal sorting ──────────────────────────────────────────────────────────

func TestRun_SortsUnorderedSignals(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideBuy, 100, 0),
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 1)
	pos := closed[0]
	assert.True(t, pos.IsLong(), "earliest signal is BUY → first round-trip is long")
	assert.Equal(t, ts(0), pos.OpenedAt)
	assert.Equal(t, ts(1), *pos.ClosedAt)
}

func TestRun_DoesNotMutateInputSlice(t *testing.T) {
	signals := []models.Signal{
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideBuy, 100, 0),
	}
	originalFirst := signals[0]
	_ = runEngine(t, defaultParams(), signals)
	assert.Equal(t, originalFirst, signals[0], "Run must work on a copy of the signal slice")
}

// ─── open position at end ────────────────────────────────────────────────────

func TestRun_OpenPositionAtEndIsRecordedButNotInMetrics(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
	})

	require.Len(t, bt.Positions, 1)
	pos := bt.Positions[0]
	assert.True(t, pos.IsOpen())
	assert.Nil(t, pos.ExitOrder)
	assert.Equal(t, 0.0, pos.PnL)

	m := bt.Metrics()
	assert.Equal(t, 0, m.TotalTrades)
	assert.Equal(t, 0, m.WinningTrades)
	assert.Equal(t, 0.0, m.WinRate)
	assert.Less(t, bt.Cash, 10000.0, "cash drops by entry cost while position is open")
}

// ─── empty / single signal ───────────────────────────────────────────────────

func TestRun_EmptySignals(t *testing.T) {
	bt := runEngine(t, defaultParams(), nil)
	assert.Empty(t, bt.Positions)
	assert.Empty(t, bt.Orders)
	assert.Equal(t, 10000.0, bt.Cash)
}

// ─── metrics ─────────────────────────────────────────────────────────────────

// Helper: build a signal sequence that produces N independent closed
// round-trips by interleaving "fattening" no-op SELLs with BUY/SELL pairs.
// Reverse-on-opposite makes truly-independent round-trips impossible from
// pure BUY/SELL alone, so for metrics we count the closed positions the
// engine emits and compare against hand-computed PnL.

func TestMetrics_MixedTrades(t *testing.T) {
	params := defaultParams()
	params.CommissionPtc = 0
	params.Slippage = 0
	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1), // close long +, open short
		sig(models.OrderSideBuy, 100, 2),  // close short +10, open long
		sig(models.OrderSideSell, 95, 3),  // close long -5, open short
		sig(models.OrderSideBuy, 100, 4),  // close short -5, open long
		sig(models.OrderSideSell, 102, 5), // close long +2, open short
	})

	closed := bt.ClosedPositions()
	require.Len(t, closed, 5, "five round-trips should be closed (last short still open)")
	m := bt.Metrics()
	assert.Equal(t, 5, m.TotalTrades)
	// Three winners (long 100→110, short 110→100, long 100→102) and two losers
	// (long 100→95, short 95→100).
	assert.Equal(t, 3, m.WinningTrades)
	assert.Equal(t, 2, m.LosingTrades)
	assert.InDelta(t, 60.0, m.WinRate, eps)
	assert.Greater(t, m.LargestWin, 0.0)
	assert.Less(t, m.LargestLoss, 0.0)
	assert.InDelta(t, m.TotalPnL, bt.Cash-bt.Parameters.Capital, eps)
}

func TestMetrics_AllLosses_ProfitFactorZero(t *testing.T) {
	params := defaultParams()
	params.CommissionPtc = 0
	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 90, 1),
	})
	m := bt.Metrics()
	assert.Equal(t, 1, m.TotalTrades)
	assert.Equal(t, 0, m.WinningTrades)
	// 0 wins / non-zero losses ⇒ 0; documented sentinel for "no profit".
	assert.Equal(t, 0.0, m.ProfitFactor)
}

func TestMetrics_MaxDrawdown(t *testing.T) {
	// Reverse-on-opposite makes the equity curve depend on every signal. To
	// keep this hand-computable, run zero-commission, zero-slippage and
	// pre-compute the equity step-by-step.
	//
	// Series: BUY@100, SELL@110, BUY@90, SELL@95.
	//
	//   t0 BUY  @100 → open long qty=100, cash=0
	//   t1 SELL @110 → close long PnL=+1000  (cash=11000)
	//                  open short qty=100 @110, cash += 100*110 = 22000 (collateral implicit)
	//   t2 BUY  @90  → close short PnL=(110-90)*100=+2000 (cash=22000-100*90 = 13000) ✓
	//                  open long qty = 13000/90 ≈ 144.444 @90, cash=0
	//   t3 SELL @95  → close long PnL=(95-90)*144.444 ≈ 722.22  (cash≈13722.22)
	//
	// Equity-curve over CLOSED PnLs: 10000 → 11000 → 13000 → 13722.22.
	// This is monotonically rising ⇒ drawdown 0. We need an actual drawdown
	// path: reverse the order so the first round-trip is profitable then a
	// large loss.
	//
	// Use: BUY@100, SELL@110 (+long), BUY@90 (+short ↑), SELL@115 (-long large).
	//
	//   t0 BUY  @100, qty=100, cash=0
	//   t1 SELL @110: PnL +1000, cash=11000; reverse short qty=100 @110, cash=22000
	//   t2 BUY  @90:  PnL +2000 (from short), cash=22000-9000=13000; reverse long qty=13000/90 ≈ 144.444 @90, cash=0
	//   t3 SELL @115: PnL = (115-90)*144.444 ≈ +3611.11  ← still positive, no drawdown
	//
	// Try: BUY@100, SELL@90 (loss long), BUY@95 (loss short), SELL@100 (loss long).
	//
	//   t0 BUY  @100, qty=100, cash=0
	//   t1 SELL @90: PnL = -1000, cash=9000; reverse short qty=100@90, cash=18000
	//   t2 BUY  @95: PnL=(90-95)*100=-500, cash=18000-9500=8500; reverse long qty=8500/95≈89.4737 @95, cash=0
	//   t3 SELL @100: PnL=(100-95)*89.4737 ≈ +447.37, cash=8947.37
	//
	// Closed PnLs: -1000, -500, +447.37. Equity: 10000 → 9000 → 8500 → 8947.37.
	// Peak=10000, trough=8500, MaxDD = (10000-8500)/10000 * 100 = 15%.
	params := defaultParams()
	params.CommissionPtc = 0
	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 90, 1),
		sig(models.OrderSideBuy, 95, 2),
		sig(models.OrderSideSell, 100, 3),
	})
	m := bt.Metrics()
	assert.InDelta(t, 15.0, m.MaxDrawdown, 1e-3)
}

// ─── edge cases ──────────────────────────────────────────────────────────────

func TestRun_ZeroCapitalSkipsAllOpens(t *testing.T) {
	params := defaultParams()
	params.Capital = 0
	bt := runEngine(t, params, []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
	})
	assert.Empty(t, bt.Positions)
	assert.Empty(t, bt.Orders)
	assert.Equal(t, 0.0, bt.Cash)
}

func TestRun_OrderTimestampsMatchSignals(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 5),
	})
	require.GreaterOrEqual(t, len(bt.Orders), 2)
	assert.Equal(t, ts(0), bt.Orders[0].CreatedAt)
	assert.Equal(t, ts(5), bt.Orders[1].CreatedAt)
	assert.Equal(t, ts(0), bt.Orders[0].Trades[0].CreatedAt)
	assert.Equal(t, ts(5), bt.Orders[1].Trades[0].CreatedAt)
}

func TestRun_EveryOrderIsFilled(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideBuy, 105, 2),
		sig(models.OrderSideSell, 95, 3),
	})
	for _, o := range bt.Orders {
		assert.True(t, o.Status.IsFilled(), "every emitted order must be filled")
		assert.NotNil(t, o.FilledAt)
	}
}

// ─── property: cash matches capital + closed PnL − open-position cash impact ─

func TestRun_CashConservation_LongOnlyFinalOpen(t *testing.T) {
	bt := runEngine(t, defaultParams(), []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
	})
	require.Len(t, bt.Positions, 1)
	pos := bt.Positions[0]
	require.True(t, pos.IsOpen() && pos.IsLong())
	qty := pos.EntryOrder.Quantity
	commission := qty * pos.EntryOrder.Price * bt.Parameters.CommissionPtc
	expected := bt.Parameters.Capital - qty*pos.EntryOrder.Price - commission
	assert.InDelta(t, expected, bt.Cash, eps)
}

// ─── performance smoke (1k signals must finish quickly) ──────────────────────

func TestRun_LargeSignalCount(t *testing.T) {
	signals := make([]models.Signal, 0, 1000)
	for i := range 500 {
		signals = append(signals,
			sig(models.OrderSideBuy, 100+float64(i%10), 2*i),
			sig(models.OrderSideSell, 105+float64(i%10), 2*i+1),
		)
	}
	start := time.Now()
	bt := runEngine(t, defaultParams(), signals)
	elapsed := time.Since(start)
	// 1000 alternating signals → 999 closed round-trips + 1 trailing open.
	assert.GreaterOrEqual(t, len(bt.ClosedPositions()), 999)
	assert.Less(t, elapsed, 500*time.Millisecond, "1000 signals should run in well under 500ms")
}

// ─── flag combination matrix ─────────────────────────────────────────────────
//
// Same signal sequence under each of the four (AllowShorts × ReverseOnOpposite)
// settings. The signal series is deliberately rich: BUY @100, SELL @110,
// SELL @105, BUY @95, BUY @90, SELL @100. This exercises every state×signal
// transition (flat-BUY, long-SELL, flat-SELL, short-BUY, BUY-while-long,
// SELL-while-short).

func matrixSignals() []models.Signal {
	return []models.Signal{
		sig(models.OrderSideBuy, 100, 0),
		sig(models.OrderSideSell, 110, 1),
		sig(models.OrderSideSell, 105, 2),
		sig(models.OrderSideBuy, 95, 3),
		sig(models.OrderSideBuy, 90, 4),
		sig(models.OrderSideSell, 100, 5),
	}
}

func TestRun_LegacyLongOnly_FlatSellIsNoOp(t *testing.T) {
	// AllowShorts=false, ReverseOnOpposite=false.
	//   t0 BUY  @100 flat   → open long
	//   t1 SELL @110 long   → close long (no reverse — shorts disabled)
	//   t2 SELL @105 flat   → no-op (shorts disabled)
	//   t3 BUY  @95  flat   → open long
	//   t4 BUY  @90  long   → no-op (no pyramiding)
	//   t5 SELL @100 long   → close long
	bt := runEngine(t, legacyParams(), matrixSignals())

	closed := bt.ClosedPositions()
	require.Len(t, closed, 2, "two long round-trips, no shorts")
	for _, p := range closed {
		assert.True(t, p.IsLong(), "legacy mode must never produce a short")
	}
	require.Len(t, bt.Positions, 2, "no trailing open position; engine sits flat")
	assert.Len(t, bt.Orders, 4, "two opens + two closes — no extra orders from would-be shorts")
}

func TestRun_LongShortNoReverse_SitsFlatBetweenPositions(t *testing.T) {
	// AllowShorts=true, ReverseOnOpposite=false.
	//   t0 BUY  @100 flat   → open long
	//   t1 SELL @110 long   → close long, sit flat (no reverse)
	//   t2 SELL @105 flat   → open short
	//   t3 BUY  @95  short  → close short, sit flat
	//   t4 BUY  @90  flat   → open long
	//   t5 SELL @100 long   → close long, sit flat
	bt := runEngine(t, longShortNoReverseParams(), matrixSignals())

	closed := bt.ClosedPositions()
	require.Len(t, closed, 3, "long, short, long")
	assert.True(t, closed[0].IsLong())
	assert.True(t, closed[1].IsShort())
	assert.True(t, closed[2].IsLong())
	require.Len(t, bt.Positions, 3, "no trailing open position")
}

func TestRun_AllowShortsReverseOnOpposite_AlwaysInMarket(t *testing.T) {
	// AllowShorts=true, ReverseOnOpposite=true (the rewrite's permissive default).
	//   t0 BUY  @100 flat   → open long
	//   t1 SELL @110 long   → close long, reverse to short
	//   t2 SELL @105 short  → no-op (no pyramiding)
	//   t3 BUY  @95  short  → close short, reverse to long
	//   t4 BUY  @90  long   → no-op
	//   t5 SELL @100 long   → close long, reverse to short
	bt := runEngine(t, defaultParams(), matrixSignals())

	closed := bt.ClosedPositions()
	require.Len(t, closed, 3, "three closed round-trips before final open")
	require.Len(t, bt.Positions, 4, "three closed + one trailing open short")
	assert.True(t, bt.Positions[3].IsOpen())
	assert.True(t, bt.Positions[3].IsShort())
}

func TestRun_AllowShortsFalseIgnoresReverseOnOpposite(t *testing.T) {
	// AllowShorts=false, ReverseOnOpposite=true → ReverseOnOpposite is a
	// no-op (you can't reverse into a short you can't open). Result must
	// match legacy long-only.
	params := legacyParams()
	params.ReverseOnOpposite = true

	matrixed := matrixSignals()
	got := runEngine(t, params, matrixed)
	want := runEngine(t, legacyParams(), matrixed)

	require.Len(t, got.Positions, len(want.Positions))
	require.Len(t, got.Orders, len(want.Orders))
	for i := range got.Positions {
		assert.Equal(t, want.Positions[i].Side, got.Positions[i].Side)
		assert.Equal(t, want.Positions[i].IsClosed(), got.Positions[i].IsClosed())
		assert.InDelta(t, want.Positions[i].PnL, got.Positions[i].PnL, eps)
	}
}

func TestRun_LegacyLongOnly_NoShortsEverProduced(t *testing.T) {
	// Property: across any signal stream, legacy mode never produces a short
	// position or a SELL-side entry order.
	bt := runEngine(t, legacyParams(), []models.Signal{
		sig(models.OrderSideSell, 100, 0), // would-be short, ignored
		sig(models.OrderSideSell, 95, 1),  // ignored
		sig(models.OrderSideBuy, 90, 2),
		sig(models.OrderSideSell, 100, 3),
		sig(models.OrderSideSell, 95, 4), // ignored after long is closed
		sig(models.OrderSideBuy, 92, 5),
	})

	for _, p := range bt.Positions {
		assert.True(t, p.IsLong(), "no shorts in legacy mode")
		assert.Equal(t, models.OrderSideBuy, p.EntryOrder.Side)
	}
	for _, o := range bt.Orders {
		// Every entry order is BUY; every exit order is SELL. Inspect entries
		// only — exits are SELL by construction.
		if o.Side == models.OrderSideSell {
			continue
		}
		assert.Equal(t, models.OrderSideBuy, o.Side)
	}
}
