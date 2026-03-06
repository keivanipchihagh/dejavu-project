package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
)

// GetBacktest returns a backtest
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	backtest, err := h.backtestRepo.Get(ctx, id)
	if err != nil {
		return nil, pkg.ErrBacktestNotFound
	}
	return backtest, nil
}

// ListBacktests returns a list of backtests
func (h *Handler) ListBacktests(ctx context.Context) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx)
}

// RunBacktest runs a backtest
func (h *Handler) RunBacktest(ctx context.Context, strategyId string, parameters *structpb.Struct, backtestParameters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Backtest, error) {
	// Run strategy
	signals, err := h.RunStrategy(ctx, strategyId, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	// Create backtest module
	backtestModule, err := backtest.NewBacktestModule(backtestParameters)
	if err != nil {
		return nil, err
	}
	// Run backtest
	backtest, err := backtestModule.Run(signals)
	if err != nil {
		return nil, err
	}
	// Save backtest
	err = h.backtestRepo.Create(ctx, *backtest)
	if err != nil {
		return nil, err
	}
	return backtest, nil
}
