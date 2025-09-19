package api

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/handlers"
	"github.com/dejavu-project/services/artemis/pkg/pb/v1"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedArtemisServiceServer
	handler handlers.Handler
	logger  *logrus.Entry
}

// NewServer creates a new artemis handler
func NewServer(
	handler handlers.Handler,
) *Server {
	return &Server{
		handler: handler,
		logger:  logrus.WithField("module", "server"),
	}
}

func (s *Server) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	return &pb.ListIndicatorsResponse{}, nil
}

func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	return &pb.ListStrategiesResponse{}, nil
}

func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	return &pb.RunBacktestResponse{}, nil
}

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}

	var brokerStructs []*pb.Broker
	for _, broker := range brokers {
		bs := &pb.Broker{
			Id:   broker.Id,
			Name: broker.Name,
		}
		brokerStructs = append(brokerStructs, bs)
	}

	return &pb.ListBrokersResponse{
		Brokers: brokerStructs,
	}, nil
}

// ListSymbols returns a list of symbols
func (s *Server) ListSymbols(ctx context.Context, req *emptypb.Empty) (*pb.ListSymbolsResponse, error) {
	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}

	var symbolStructs []*pb.Symbol
	for _, symbol := range symbols {
		bs := &pb.Symbol{
			Id:   symbol.Id,
			Name: symbol.Name,
		}
		symbolStructs = append(symbolStructs, bs)
	}

	return &pb.ListSymbolsResponse{
		Symbols: symbolStructs,
	}, nil
}

// GetCandlesticks returns a list of candlesticks
func (s *Server) GetCandlesticks(ctx context.Context, req *pb.GetCandlesticksRequest) (*pb.GetCandlesticksResponse, error) {
	brokerId := req.BrokerId
	symbolId := req.SymbolId
	interval := req.Interval
	from := req.From
	to := req.To

	candlesticks, err := s.handler.GetCandlesticks(ctx, brokerId, symbolId, interval, from, to)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get candlesticks")
		return nil, err
	}

	var candlestickStructs []*pb.Candlestick
	for _, candlestick := range candlesticks {
		cs := &pb.Candlestick{
			Timestamp: candlestick.Timestamp.Unix(),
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
