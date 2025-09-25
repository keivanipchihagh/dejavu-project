package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/handlers"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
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

// ListIndicators returns a list of indicators
func (s *Server) ListIndicators(ctx context.Context, req *emptypb.Empty) (*pb.ListIndicatorsResponse, error) {
	indicators, err := s.handler.ListIndicators(ctx)
	if err != nil {
		return nil, err
	}

	indicatorStructs := lo.Map(indicators, func(indicator models.Indicator, _ int) *pb.Indicator {
		return indicatorToProto(&indicator)
	})

	return &pb.ListIndicatorsResponse{
		Indicators: indicatorStructs,
	}, nil
}

func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	return &pb.ListStrategiesResponse{}, nil
}

// func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {

// 	strategy := strategyFromProto(req.Strategy)

// 	candlesticks := lo.Map(req.Candlesticks, func(candlestick *pb.Candlestick, _ int) *hermesModels.CandleStick {
// 		return candlestickFromProto(candlestick)
// 	})

// 	s.handler.RunBacktest(ctx, strategy, candlesticks)

// 	return &pb.RunBacktestResponse{}, nil
// }

func (s *Server) GetBacktest(ctx context.Context, req *pb.GetBacktestRequest) (*pb.GetBacktestResponse, error) {
	id := uuid.MustParse(req.Id)
	backtest, err := s.handler.GetBacktest(ctx, id)
	if err != nil {
		return nil, err
	}

	return &pb.GetBacktestResponse{
		Backtest: backtestToProto(backtest),
	}, nil
}

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}

	brokerStructs := lo.Map(brokers, func(broker hermesModels.Broker, _ int) *pb.Broker {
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

	symbolStructs := lo.Map(symbols, func(symbol hermesModels.Symbol, _ int) *pb.Symbol {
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

	candlestickStructs := lo.Map(candlesticks, func(candlestick hermesModels.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(&candlestick)
	})

	return &pb.GetCandlesticksResponse{
		Candlesticks: candlestickStructs,
	}, nil
}

// ListOptimizations returns a list of optimizations
func (s *Server) ListOptimizations(ctx context.Context, req *emptypb.Empty) (*pb.ListOptimizationsResponse, error) {
	optimizations, err := s.handler.ListOptimizations(ctx)
	if err != nil {
		return nil, err
	}

	optimizationStructs := lo.Map(optimizations, func(optimization models.Optimization, _ int) *pb.Optimization {
		return optimizationToProto(&optimization)
	})

	return &pb.ListOptimizationsResponse{
		Optimizations: optimizationStructs,
	}, nil
}

// GetOptimization returns an optimization
func (s *Server) GetOptimization(ctx context.Context, req *pb.GetOptimizationRequest) (*pb.GetOptimizationResponse, error) {
	id := uuid.MustParse(req.Id)
	optimization, err := s.handler.GetOptimization(ctx, id)
	if err != nil {
		return nil, err
	}

	return &pb.GetOptimizationResponse{
		Optimization: optimizationToProto(optimization),
	}, nil
}

// RunIndicator runs an indicator
func (s *Server) RunIndicator(ctx context.Context, req *pb.RunIndicatorRequest) (*pb.RunIndicatorResponse, error) {

	candlestickStructs := lo.Map(req.Candlesticks, func(candlestick *pb.Candlestick, _ int) *hermesModels.CandleStick {
		return candlestickFromProto(candlestick)
	})

	valuesMap, err := s.handler.RunIndicator(ctx, req.Id, candlestickStructs, req.Parameters)
	if err != nil {
		return nil, err
	}

	outputs := make(map[string]*pb.Series)
	for key, values := range valuesMap {
		valuesProto := ValuesToProto(values)
		outputs[key] = valuesProto
	}

	return &pb.RunIndicatorResponse{
		Outputs: outputs,
	}, nil
}
