package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// CountCandlesticks returns the number of candles matching the selector.
func (h *Handler) CountCandlesticks(ctx context.Context, candlestickSelector *pb.CandlestickSelector) (int64, error) {
	if candlestickSelector == nil {
		return 0, status.Error(codes.InvalidArgument, "candlestick selector is required")
	}
	if candlestickSelector.From == nil || candlestickSelector.To == nil {
		return 0, status.Error(codes.InvalidArgument, "from and to are required")
	}
	broker, err := h.brokerRepo.Get(ctx, candlestickSelector.BrokerId)
	if err != nil || broker == nil {
		return 0, pkg.ErrBrokerNotFound
	}
	market, err := h.marketRepo.Get(ctx, candlestickSelector.MarketId)
	if err != nil || market == nil {
		return 0, pkg.ErrMarketNotFound
	}
	timeframe, err := h.timeframeRepo.Get(ctx, candlestickSelector.TimeframeId)
	if err != nil || timeframe == nil {
		return 0, pkg.ErrTimeframeNotFound
	}
	return h.candlestickRepo.Count(ctx, broker.Id, market.Id, *timeframe, *candlestickSelector.From, *candlestickSelector.To)
}

// ListCandlesticks returns a list of candlesticks
func (h *Handler) ListCandlesticks(ctx context.Context, candlestickSelector *pb.CandlestickSelector) ([]models.CandleStick, error) {
	if candlestickSelector == nil {
		return nil, status.Error(codes.InvalidArgument, "candlestick selector is required")
	}
	brokerId := candlestickSelector.BrokerId
	broker, err := h.brokerRepo.Get(ctx, brokerId)
	if err != nil || broker == nil {
		return nil, pkg.ErrBrokerNotFound
	}
	marketId := candlestickSelector.MarketId
	market, err := h.marketRepo.Get(ctx, marketId)
	if err != nil || market == nil {
		return nil, pkg.ErrMarketNotFound
	}
	timeframeId := candlestickSelector.TimeframeId
	timeframe, err := h.timeframeRepo.Get(ctx, timeframeId)
	if err != nil || timeframe == nil {
		return nil, pkg.ErrTimeframeNotFound
	}
	candlesticks, err := h.candlestickRepo.List(ctx, broker.Id, market.Id, *timeframe, candlestickSelector.From, candlestickSelector.To)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}
