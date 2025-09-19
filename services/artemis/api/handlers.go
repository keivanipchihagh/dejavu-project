package api

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/modules"
	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Handler struct {
	pb.UnimplementedArtemisServiceServer
	candlesticksModule modules.CandlesticksModule
}

// NewHandler creates a new artemis handler
func NewHandler(
	candlesticksModule modules.CandlesticksModule,
) *Handler {
	return &Handler{
		candlesticksModule: candlesticksModule,
	}
}

func (h *Handler) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	return &pb.ListIndicatorsResponse{}, nil
}

func (h *Handler) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	return &pb.ListStrategiesResponse{}, nil
}

func (h *Handler) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	return &pb.RunBacktestResponse{}, nil
}

func (h *Handler) GetCandlesticks(ctx context.Context, req *pb.GetCandlesticksRequest) (*pb.GetCandlesticksResponse, error) {

	broker := req.Broker
	symbol := req.Symbol
	interval := req.Interval
	from := req.From.AsTime()
	to := req.To.AsTime()

	candlesticks, err := h.candlesticksModule.GetCandlesticks(ctx, broker, symbol, interval, from, to)
	if err != nil {
		return nil, err
	}

	var candlestickStructs []*pb.Candlestick
	for _, candlestick := range candlesticks {
		cs := &pb.Candlestick{
			Timestamp: timestamppb.New(candlestick.Timestamp),
			Broker:    candlestick.Broker,
			Symbol:    candlestick.Symbol,
			Interval:  candlestick.Interval,
			Open:      candlestick.Open.String(),
			High:      candlestick.High.String(),
			Low:       candlestick.Low.String(),
			Close:     candlestick.Close.String(),
			Volume:    candlestick.Volume.String(),
		}
		candlestickStructs = append(candlestickStructs, cs)
	}

	return &pb.GetCandlesticksResponse{
		Candlesticks: candlestickStructs,
	}, nil
}
