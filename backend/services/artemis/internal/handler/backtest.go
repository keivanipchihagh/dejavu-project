package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"google.golang.org/protobuf/types/known/structpb"
)

// GetBacktest returns a backtest scoped to a user.
func (h *Handler) GetBacktest(ctx context.Context, id int32, userId int32) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id, userId)
}

// ListBacktests returns the user's backtests.
func (h *Handler) ListBacktests(ctx context.Context, userId int32) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx, userId)
}

// DeleteBacktest deletes a backtest owned by the given user. Rows owned
// by other users are not deleted (the WHERE clause filters by user_id),
// keeping cross-user isolation server-side.
func (h *Handler) DeleteBacktest(ctx context.Context, id int32, userId int32) error {
	return h.backtestRepo.Delete(ctx, id, userId)
}

// RunBacktest fetches candles via the selector, runs a backtest, and persists
// the result under the given user.
func (h *Handler) RunBacktest(ctx context.Context, userId int32, strategyId string, parameters *structpb.Struct, backtestParameters models.BacktestParameters, selector *pb.CandlestickSelector) (*models.Backtest, error) {
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	candlesticks, err := h.ListCandlesticks(ctx, selector)
	if err != nil {
		return nil, err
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
	bt.UserId = userId
	bt.Candlesticks = candlesticks
	bt.CandlestickSelector = models.CandlestickSelector{
		BrokerId:    selector.BrokerId,
		MarketId:    selector.MarketId,
		TimeframeId: selector.TimeframeId,
		From:        selector.From,
		To:          selector.To,
	}
	err = h.backtestRepo.Create(ctx, *bt)
	if err != nil {
		return nil, err
	}
	return bt, nil
}
