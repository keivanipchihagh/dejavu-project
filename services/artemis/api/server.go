package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/sirupsen/logrus"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedArtemisServiceServer
	handler *handlers.Handler
	logger  *logrus.Entry
}

var PublicPaths = []string{}

// NewServer creates a new handler
func NewServer(handler *handlers.Handler) *Server {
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

// ListStrategies returns a list of strategies
func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	strategies, err := s.handler.ListStrategies(ctx)
	if err != nil {
		return nil, err
	}

	strategyStructs := lo.Map(strategies, func(strategy models.Strategy, _ int) *pb.Strategy {
		return strategyToProto(&strategy)
	})
	return &pb.ListStrategiesResponse{
		Strategies: strategyStructs,
	}, nil
}

// RunBacktest runs a backtest
func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	backtestConfigs := backtestConfigsFromProto(req.BacktestConfigs)
	backtest, err := s.handler.RunBacktest(ctx, req.Id, req.Parameters, backtestConfigs, req.CandlestickFilter)
	if err != nil {
		return nil, err
	}

	backtestStruct := backtestToProto(backtest)

	return &pb.RunBacktestResponse{
		Backtest: backtestStruct,
	}, nil
}

// GetBacktest returns a backtest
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

// ListBacktests returns a list of backtests
func (s *Server) ListBacktests(ctx context.Context, req *emptypb.Empty) (*pb.ListBacktestsResponse, error) {
	backtests, err := s.handler.ListBacktests(ctx)
	if err != nil {
		return nil, err
	}

	backtestStructs := lo.Map(backtests, func(backtest models.Backtest, _ int) *pb.Backtest {
		return backtestToProto(&backtest)
	})

	return &pb.ListBacktestsResponse{
		Backtests: backtestStructs,
	}, nil
}

// ListCandlesticks returns a list of candlesticks
func (s *Server) ListCandlesticks(ctx context.Context, req *pb.ListCandlesticksRequest) (*pb.ListCandlesticksResponse, error) {
	candlesticks, err := s.handler.ListCandlesticks(ctx, req.CandlestickFilter)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get candlesticks")
		return nil, err
	}

	candlestickStructs := lo.Map(candlesticks, func(candlestick hermesModels.CandleStick, _ int) *pb.Candlestick {
		return candlestickToProto(&candlestick)
	})

	return &pb.ListCandlesticksResponse{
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
	valuesMap, err := s.handler.RunIndicator(ctx, req.Id, req.Parameters, req.CandlestickFilter)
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

// RunStrategy runs a strategy
func (s *Server) RunStrategy(ctx context.Context, req *pb.RunStrategyRequest) (*pb.RunStrategyResponse, error) {
	signals, err := s.handler.RunStrategy(ctx, req.Id, req.Parameters, req.CandlestickFilter)
	if err != nil {
		return nil, err
	}

	signalStructs := lo.Map(signals, func(signal models.Signal, _ int) *pb.Signal {
		return signalToProto(signal)
	})

	return &pb.RunStrategyResponse{
		Signals: signalStructs,
	}, nil
}

// RunOptimization runs an optimization
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	backtestConfigs := backtestConfigsFromProto(req.BacktestConfigs)
	optimization, err := s.handler.RunOptimization(ctx, req.Id, req.Parameters, backtestConfigs, req.CandlestickFilter)
	if err != nil {
		return nil, err
	}

	optimizationStruct := optimizationToProto(optimization)

	return &pb.RunOptimizationResponse{
		Optimization: optimizationStruct,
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

// ListIntervals returns a list of symbols
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		return nil, err
	}

	intervalStructs := lo.Map(intervals, func(interval models.Interval, _ int) *pb.Interval {
		return intervalToProto(&interval)
	})

	return &pb.ListIntervalsResponse{
		Intervals: intervalStructs,
	}, nil
}
