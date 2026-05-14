package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/optimizers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// RunOptimization fetches candles via the selector, runs grid-search over the
// supplied parameter grid, and persists the optimization (plus its child
// backtests) under the given user.
func (h *Handler) RunOptimization(ctx context.Context, userId int32, strategyId string, parameters map[string]*structpb.ListValue, backtestParameters models.BacktestParameters, selector *pb.CandlestickSelector) (*models.Optimization, error) {
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	candlesticks, err := h.ListCandlesticks(ctx, selector)
	if err != nil {
		return nil, err
	}
	optimizer, err := optimizers.NewGridSearch(backtestParameters)
	if err != nil {
		return nil, err
	}
	parametersGrid := optimizers.GetParametersGrid(parameters)
	optimization, err := optimizer.Run(ctx, strategy.BaseStrategy, strategy.Runner, parametersGrid, candlesticks)
	if err != nil {
		return nil, err
	}
	optimization.UserId = userId
	optimization.Strategy = strategy.BaseStrategy
	optimization.CandlestickSelector = models.CandlestickSelector{
		BrokerId:    selector.BrokerId,
		MarketId:    selector.MarketId,
		TimeframeId: selector.TimeframeId,
		From:        selector.From,
		To:          selector.To,
	}
	for i := range optimization.Backtests {
		optimization.Backtests[i].UserId = userId
		optimization.Backtests[i].CandlestickSelector = optimization.CandlestickSelector
	}
	err = h.optimizationRepo.Create(ctx, *optimization)
	if err != nil {
		return nil, err
	}
	return optimization, nil
}

// ListOptimizations returns the user's optimizations.
func (h *Handler) ListOptimizations(ctx context.Context, userId int32) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx, userId)
}

// GetOptimization returns the user's optimization by id.
func (h *Handler) GetOptimization(ctx context.Context, id int32, userId int32) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id, userId)
}

// DeleteOptimization deletes the user's optimization by id.
func (h *Handler) DeleteOptimization(ctx context.Context, id int32, userId int32) error {
	return h.optimizationRepo.Delete(ctx, id, userId)
}
