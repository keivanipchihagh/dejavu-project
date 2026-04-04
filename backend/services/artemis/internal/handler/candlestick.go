package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
	symbolId := candlestickSelector.SymbolId
	symbol, err := h.symbolRepo.Get(ctx, symbolId)
	if err != nil || symbol == nil {
		return nil, pkg.ErrSymbolNotFound
	}
	intervalId := candlestickSelector.IntervalId
	interval, err := h.intervalRepo.Get(ctx, intervalId)
	if err != nil || interval == nil {
		return nil, pkg.ErrIntervalNotFound
	}
	from := candlestickSelector.From
	to := candlestickSelector.To
	candlesticks, err := h.candlestickRepo.List(ctx, broker.Name, symbol.Name, *interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}
