package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/dejavu-project/services/artemis/pkg/models"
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
	return &pb.ListIndicatorsResponse{
		Indicators: indicatorsToProtos(indicators),
	}, nil
}

// ListStrategies returns a list of strategies
func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	strategies, err := s.handler.ListStrategies(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListStrategiesResponse{
		Strategies: strategiesToProtos(strategies),
	}, nil
}

// RunBacktest runs a backtest
func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	backtestConfigs := backtestConfigsFromProto(req.BacktestConfigs)
	// Convert candlesticks to models
	candlesticks := candlesticksToModels(req.Candlesticks)
	// Run backtest
	backtest, err := s.handler.RunBacktest(ctx, req.Id, req.Parameters, backtestConfigs, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunBacktestResponse{
		Backtest: backtestToProto(backtest),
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
	return &pb.ListBacktestsResponse{
		Backtests: backtestsToProtos(backtests),
	}, nil
}

// ListCandlesticks returns a list of candlesticks
func (s *Server) ListCandlesticks(ctx context.Context, req *pb.ListCandlesticksRequest) (*pb.ListCandlesticksResponse, error) {
	candlesticks, err := s.handler.ListCandlesticks(ctx, req.CandlestickSelector)
	if err != nil {
		s.logger.WithError(err).Error("Failed to get candlesticks")
		return nil, err
	}
	return &pb.ListCandlesticksResponse{
		Candlesticks: candlesticksToProtos(candlesticks),
	}, nil
}

// ListOptimizations returns a list of optimizations
func (s *Server) ListOptimizations(ctx context.Context, req *emptypb.Empty) (*pb.ListOptimizationsResponse, error) {
	optimizations, err := s.handler.ListOptimizations(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListOptimizationsResponse{
		Optimizations: optimizationsToProtos(optimizations),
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
	// Convert candlesticks to models
	candlesticks := candlesticksToModels(req.Candlesticks)
	// Run indicator
	valuesMap, err := s.handler.RunIndicator(ctx, req.Id, req.Parameters, candlesticks)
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
	// Convert candlesticks to models
	candlesticks := candlesticksToModels(req.Candlesticks)
	// Run strategy
	signals, err := s.handler.RunStrategy(ctx, req.Id, req.Parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunStrategyResponse{
		Signals: signalsToProtos(signals),
	}, nil
}

// RunOptimization runs an optimization
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	backtestConfigs := backtestConfigsFromProto(req.BacktestConfigs)
	// Convert candlesticks to models
	candlesticks := lo.Map(req.Candlesticks, func(candlestick *pb.Candlestick, _ int) models.CandleStick {
		return candlestickToModel(candlestick)
	})
	// Run optimization
	optimization, err := s.handler.RunOptimization(ctx, req.Id, req.Parameters, backtestConfigs, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunOptimizationResponse{
		Optimization: optimizationToProto(optimization),
	}, nil
}

// ListBrokers returns a list of brokers
func (s *Server) ListBrokers(ctx context.Context, req *emptypb.Empty) (*pb.ListBrokersResponse, error) {
	brokers, err := s.handler.ListBrokers(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListBrokersResponse{
		Brokers: brokersToProtos(brokers),
	}, nil
}

// ListSymbols returns a list of symbols
func (s *Server) ListSymbols(ctx context.Context, req *emptypb.Empty) (*pb.ListSymbolsResponse, error) {
	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListSymbolsResponse{
		Symbols: symbolsToProtos(symbols),
	}, nil
}

// ListIntervals returns a list of symbols
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListIntervalsResponse{
		Intervals: intervalsToProtos(intervals),
	}, nil
}
