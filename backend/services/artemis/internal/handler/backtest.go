package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
)

// GetBacktest returns a backtest
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id)
}

// ListBacktests returns a list of backtests
func (h *Handler) ListBacktests(ctx context.Context) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx)
}

// DeleteBacktest deletes a backtest
func (h *Handler) DeleteBacktest(ctx context.Context, id uuid.UUID) error {
	return h.backtestRepo.Delete(ctx, id)
}

// RunBacktest runs a backtest
func (h *Handler) RunBacktest(ctx context.Context, strategyId string, parameters *structpb.Struct, backtestParameters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Backtest, error) {
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	backtestParameters.Strategy = strategy.BaseStrategy
	signals, err := h.RunStrategy(ctx, strategyId, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	backtestModule, err := backtest.NewBacktestModule(backtestParameters)
	if err != nil {
		return nil, err
	}
	bt, err := backtestModule.Run(signals)
	if err != nil {
		return nil, err
	}
	err = h.backtestRepo.Create(ctx, *bt)
	if err != nil {
		return nil, err
	}
	return bt, nil
}
