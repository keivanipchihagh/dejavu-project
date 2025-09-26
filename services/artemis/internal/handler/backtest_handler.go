package handlers

import (
	"context"

	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
)

// GetBacktest returns a backtest information
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id)
}

func (h *Handler) RunBacktest(ctx context.Context, strategy models.Strategy, candlesticks []*hermesModels.CandleStick) {

	// config := &models.BacktestConfig{
	// 	InitialCapital: decimal.NewFromFloat(10000.0), // $10,000 starting capital
	// 	CommissionPtc:  decimal.NewFromFloat(0.001),   // 0.1% commission
	// }

	// runner, err := backtest.NewBacktest(config)
	// if err != nil {
	// 	return err
	// }
}
