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

// RunOptimization runs an optimization
func (h *Handler) RunOptimization(ctx context.Context, strategyId string, parameters map[string]*structpb.ListValue, backtestParmaters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Optimization, error) {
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
	err = h.optimizationRepo.Create(ctx, *optimization)
	if err != nil {
		return nil, err
	}
	return optimization, nil
}

// ListOptimizations returns a list of optimizations
func (h *Handler) ListOptimizations(ctx context.Context) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx)
}

// GetOptimization returns an optimization
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id)
}

// DeleteOptimization deletes an optimization
func (h *Handler) DeleteOptimization(ctx context.Context, id uuid.UUID) error {
	return h.optimizationRepo.Delete(ctx, id)
}
