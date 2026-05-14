package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/internal/walkforward"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// RunWalkForward fetches candles for the selector, executes the
// walk-forward analysis (delegated to the walkforward package), and
// persists the result under the supplied user.
//
// The orchestrator validates the config (positive durations + known
// mode) and returns a meaningful sentinel on misuse; we surface those
// directly to the api layer so the client gets 400 rather than 500.
func (h *Handler) RunWalkForward(
	ctx context.Context,
	userId int32,
	strategyId string,
	parameters map[string]*structpb.ListValue,
	backtestParameters models.BacktestParameters,
	selector *pb.CandlestickSelector,
	cfg models.WalkForwardConfig,
	sampleRate float64,
) (*models.WalkForward, error) {
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	if sampleRate <= 0 || sampleRate > 1 {
		sampleRate = 1
	}
	if selector == nil || selector.From == nil || selector.To == nil {
		// Walk-forward requires a bounded range to schedule against;
		// "default to whatever exists" doesn't make sense here.
		return nil, pkg.ErrWalkForwardInvalidConfig
	}

	candlesticks, err := h.ListCandlesticks(ctx, selector)
	if err != nil {
		return nil, err
	}

	wf, err := walkforward.Run(
		ctx, strategy, parameters, backtestParameters,
		candlesticks, cfg, sampleRate,
		*selector.From, *selector.To,
	)
	if err != nil {
		return nil, err
	}

	wf.UserId = userId
	wf.CandlestickSelector = models.CandlestickSelector{
		BrokerId:    selector.BrokerId,
		MarketId:    selector.MarketId,
		TimeframeId: selector.TimeframeId,
		From:        selector.From,
		To:          selector.To,
	}
	// Stamp user id onto the embedded backtests + child optimizations
	// so persistence and any later per-row inspection still respects
	// ownership. Each segment carries an IS optimization (with its own
	// child backtests) and an OOS backtest.
	for i := range wf.Segments {
		wf.Segments[i].OutOfSampleBacktest.UserId = userId
		wf.Segments[i].OutOfSampleBacktest.CandlestickSelector = wf.CandlestickSelector
		wf.Segments[i].InSampleOptimization.UserId = userId
		wf.Segments[i].InSampleOptimization.CandlestickSelector = wf.CandlestickSelector
		for j := range wf.Segments[i].InSampleOptimization.Backtests {
			wf.Segments[i].InSampleOptimization.Backtests[j].UserId = userId
			wf.Segments[i].InSampleOptimization.Backtests[j].CandlestickSelector = wf.CandlestickSelector
		}
	}

	if err := h.walkForwardRepo.Create(ctx, *wf); err != nil {
		return nil, err
	}
	return wf, nil
}

func (h *Handler) ListWalkForwards(ctx context.Context, userId int32) ([]models.WalkForward, error) {
	return h.walkForwardRepo.List(ctx, userId)
}

func (h *Handler) GetWalkForward(ctx context.Context, id int32, userId int32) (*models.WalkForward, error) {
	return h.walkForwardRepo.Get(ctx, id, userId)
}

func (h *Handler) DeleteWalkForward(ctx context.Context, id int32, userId int32) error {
	return h.walkForwardRepo.Delete(ctx, id, userId)
}
