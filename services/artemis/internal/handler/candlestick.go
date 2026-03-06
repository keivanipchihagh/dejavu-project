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
	// Validate request
	if candlestickSelector == nil {
		return nil, status.Error(codes.InvalidArgument, "candlestick selector is required")
	}
	// Get broker
	brokerId := candlestickSelector.BrokerId
	broker, err := h.brokerRepo.Get(ctx, brokerId)
	if err != nil || broker == nil {
		return nil, pkg.ErrBrokerNotFound
	}
	// Get symbol
	symbolId := candlestickSelector.SymbolId
	symbol, err := h.symbolRepo.Get(ctx, symbolId)
	if err != nil || symbol == nil {
		return nil, pkg.ErrSymbolNotFound
	}
	// Get interval
	intervalId := candlestickSelector.IntervalId
	interval, err := h.intervalRepo.Get(ctx, intervalId)
	if err != nil || interval == nil {
		return nil, pkg.ErrIntervalNotFound
	}
	// Get candlesticks
	from := candlestickSelector.From
	to := candlestickSelector.To
	candlesticks, err := h.candlestickRepo.List(ctx, broker.Name, symbol.Name, *interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}
