package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/optimizers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
)

// RunOptimization runs an optimization and persists it under the given user.
func (h *Handler) RunOptimization(ctx context.Context, userId int32, strategyId string, parameters map[string]*structpb.ListValue, backtestParmaters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Optimization, error) {
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	optimizer, err := optimizers.NewGridSearch(backtestParmaters)
	if err != nil {
		return nil, err
	}
	parametersGrid := optimizers.GetParametersGrid(parameters)
	optimization, err := optimizer.Run(strategy.Runner, parametersGrid, candlesticks)
	if err != nil {
		return nil, err
	}
	optimization.UserId = userId
	for i := range optimization.Backtests {
		optimization.Backtests[i].UserId = userId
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
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID, userId int32) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id, userId)
}

// DeleteOptimization deletes the user's optimization by id.
func (h *Handler) DeleteOptimization(ctx context.Context, id uuid.UUID, userId int32) error {
	return h.optimizationRepo.Delete(ctx, id, userId)
}
