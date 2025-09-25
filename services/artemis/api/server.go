package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/handlers"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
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

func (s *Server) GetBacktest(ctx context.Context, req *pb.GetBacktestRequest) (*pb.GetBacktestResponse, error) {
	id := uuid.MustParse(req.Id)
	backtest, err := s.handler.GetBacktest(ctx, id)
	if err != nil {
		return nil, err
	}

	backtestStruct := backtestToProto(backtest)

	return &pb.GetBacktestResponse{
		Backtest: backtestStruct,
	}, nil
}

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}

	brokerStructs := lo.Map(brokers, func(broker models.Broker, _ int) *pb.Broker {
		return brokerToProto(&broker)
	})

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

	symbolStructs := lo.Map(symbols, func(symbol models.Symbol, _ int) *pb.Symbol {
		return symbolToProto(&symbol)
	})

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

	candlestickStructs := lo.Map(candlesticks, func(candlestick models.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(&candlestick)
	})

	return &pb.GetCandlesticksResponse{
		Candlesticks: candlestickStructs,
	}, nil
}
