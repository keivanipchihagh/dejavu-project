// Package walkforward implements walk-forward analysis: a sequence of
// (in-sample optimize → out-of-sample backtest) segments that step
// forward across a candle range. The chained OOS results detect
// parameter overfitting that a single backtest can't see.
//
// The orchestrator is a thin coordinator on top of the existing
// optimizers + backtest packages — it does NOT re-implement the
// engine, it only schedules windows and dispatches.
package walkforward

import (
	"context"
	"math/rand/v2"
	"time"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/optimizers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// segment is the internal scheduling output before we touch any
// candle data. Boundaries are unix seconds, half-open conventions
// match Postgres: [from, to).
type segment struct {
	isFrom, isTo, oosFrom, oosTo int64
}

// buildSchedule produces the sequence of (IS, OOS) windows for the
// supplied range and config. Returns ErrWalkForwardNoSegments if no
// segment fits — e.g. the candle range is shorter than IS+OOS.
//
// Rolling: IS window slides forward by step_seconds each step,
// keeping its size constant.
// Anchored: IS start is fixed; IS grows by step_seconds each step.
func buildSchedule(rangeFrom, rangeTo int64, cfg models.WalkForwardConfig) ([]segment, error) {
	if cfg.IsWindowSeconds <= 0 || cfg.OosWindowSeconds <= 0 || cfg.StepSeconds <= 0 {
		return nil, pkg.ErrWalkForwardInvalidConfig
	}
	if cfg.Mode != models.WalkForwardModeRolling && cfg.Mode != models.WalkForwardModeAnchored {
		return nil, pkg.ErrWalkForwardInvalidConfig
	}

	var out []segment
	isFrom := rangeFrom
	for {
		// In rolling mode the IS window has a fixed start; in
		// anchored mode the IS window's start is *always* rangeFrom
		// and its end grows.
		var curIsFrom int64
		if cfg.Mode == models.WalkForwardModeAnchored {
			curIsFrom = rangeFrom
		} else {
			curIsFrom = isFrom
		}
		isTo := isFrom + cfg.IsWindowSeconds
		oosFrom := isTo
		oosTo := oosFrom + cfg.OosWindowSeconds

		// If the OOS window doesn't fit inside the overall range, we
		// stop — every emitted segment must have a complete OOS.
		if oosTo > rangeTo {
			break
		}
		out = append(out, segment{
			isFrom:  curIsFrom,
			isTo:    isTo,
			oosFrom: oosFrom,
			oosTo:   oosTo,
		})
		isFrom += cfg.StepSeconds
	}
	if len(out) == 0 {
		return nil, pkg.ErrWalkForwardNoSegments
	}
	return out, nil
}

// sliceCandles returns the subslice of candles whose timestamps fall
// in [fromSec, toSec). Candles are assumed sorted ascending — the
// repo's List returns them that way.
func sliceCandles(candles []models.CandleStick, fromSec, toSec int64) []models.CandleStick {
	from := time.Unix(fromSec, 0).UTC()
	to := time.Unix(toSec, 0).UTC()

	// Find lo: first index with timestamp >= from.
	lo := 0
	for lo < len(candles) && candles[lo].Timestamp.Before(from) {
		lo++
	}
	// Find hi: first index with timestamp >= to.
	hi := lo
	for hi < len(candles) && candles[hi].Timestamp.Before(to) {
		hi++
	}
	return candles[lo:hi]
}

// pickBestByReturn returns the child backtest with the highest
// totalReturn. Used to choose the IS winner whose params will be
// applied to the OOS slice. Per-product decision (Q2): always
// totalReturn for the MVP.
func pickBestByReturn(bts []models.Backtest) *models.Backtest {
	if len(bts) == 0 {
		return nil
	}
	bestIdx := 0
	bestRet := bts[0].Metrics().TotalReturn
	for i := 1; i < len(bts); i++ {
		r := bts[i].Metrics().TotalReturn
		if r > bestRet {
			bestRet = r
			bestIdx = i
		}
	}
	return &bts[bestIdx]
}

// extractStrategyStructForBacktest reconstructs the per-combo
// strategy parameters from a winning child backtest. The optimizer
// stamps the combo's resolved values onto the child's
// BacktestParameters.Strategy.Parameters[].Default field; we read
// them back into a structpb.Struct so the OOS backtest can use the
// same strategy runner with the same inputs.
func extractStrategyStructForBacktest(bt models.Backtest) (*structpb.Struct, error) {
	out := &structpb.Struct{Fields: map[string]*structpb.Value{}}
	for _, p := range bt.Parameters.Strategy.Parameters {
		v, err := structpb.NewValue(p.Default)
		if err != nil {
			return nil, err
		}
		out.Fields[p.Name] = v
	}
	return out, nil
}

// Run executes the walk-forward analysis. ctx is honored between
// segments (and inside grid_search inside each IS optimization), so
// a long run cancels promptly when the client disconnects.
func Run(
	ctx context.Context,
	strategy strategies.Strategy,
	parametersGrid map[string]*structpb.ListValue,
	backtestParameters models.BacktestParameters,
	candles []models.CandleStick,
	cfg models.WalkForwardConfig,
	sampleRate float64,
	rangeFrom, rangeTo int64,
) (*models.WalkForward, error) {
	schedule, err := buildSchedule(rangeFrom, rangeTo, cfg)
	if err != nil {
		return nil, err
	}

	optimizer, err := optimizers.NewGridSearch(backtestParameters)
	if err != nil {
		return nil, err
	}

	segments := make([]models.WalkForwardSegment, 0, len(schedule))
	for _, s := range schedule {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		// ----- IS optimization -----
		isCandles := sliceCandles(candles, s.isFrom, s.isTo)
		if len(isCandles) == 0 {
			// Not enough data in this IS slice — skip. Realistic when
			// the user picks a window narrower than the candle gaps.
			continue
		}
		isGrid := optimizers.SampleGrid(optimizers.GetParametersGrid(parametersGrid), sampleRate)
		isOpt, err := optimizer.Run(ctx, strategy.BaseStrategy, strategy.Runner, isGrid, isCandles)
		if err != nil {
			return nil, err
		}
		isOpt.SampleRate = sampleRate

		winner := pickBestByReturn(isOpt.Backtests)
		if winner == nil {
			continue
		}

		// ----- OOS evaluation -----
		oosCandles := sliceCandles(candles, s.oosFrom, s.oosTo)
		if len(oosCandles) == 0 {
			continue
		}
		oosParams, err := extractStrategyStructForBacktest(*winner)
		if err != nil {
			return nil, err
		}
		oosSignals, err := strategy.Runner(oosParams, oosCandles)
		if err != nil {
			return nil, err
		}
		btParamsOos := backtestParameters
		btParamsOos.Strategy = winner.Parameters.Strategy
		btModule, err := backtest.NewBacktestModule(btParamsOos)
		if err != nil {
			return nil, err
		}
		oosBt, err := btModule.Run(oosSignals)
		if err != nil {
			return nil, err
		}
		oosBt.Candlesticks = oosCandles

		segments = append(segments, models.WalkForwardSegment{
			IsFrom:               s.isFrom,
			IsTo:                 s.isTo,
			OosFrom:              s.oosFrom,
			OosTo:                s.oosTo,
			InSampleOptimization: *isOpt,
			OutOfSampleBacktest:  *oosBt,
		})
	}

	if len(segments) == 0 {
		return nil, pkg.ErrWalkForwardNoSegments
	}

	return &models.WalkForward{
		Id:         rand.Int32(),
		Strategy:   strategy.BaseStrategy,
		Config:     cfg,
		SampleRate: sampleRate,
		Segments:   segments,
		CreatedAt:  time.Now().UTC(),
	}, nil
}
