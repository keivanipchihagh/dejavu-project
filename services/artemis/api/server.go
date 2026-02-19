package api

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	handlers "github.com/dejavu-project/services/artemis/internal/handler"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	indicators := s.handler.ListIndicators(ctx)
	return &pb.ListIndicatorsResponse{
		Indicators: indicatorsToProto(indicators),
	}, nil
}

// ListStrategies returns a list of strategies
func (s *Server) ListStrategies(ctx context.Context, req *emptypb.Empty) (*pb.ListStrategiesResponse, error) {
	strategies := s.handler.ListStrategies(ctx)
	return &pb.ListStrategiesResponse{
		Strategies: strategiesToProto(strategies),
	}, nil
}

// RunBacktest runs a backtest
func (s *Server) RunBacktest(ctx context.Context, req *pb.RunBacktestRequest) (*pb.RunBacktestResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	backtestParmaters := backtestParametersToModel(req.BacktestParameters)
	// Run backtest
	backtest, err := s.handler.RunBacktest(ctx, req.Id, req.Parameters, backtestParmaters, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunBacktestResponse{
		Backtest: backtestToProto(backtest),
	}, nil
}

// GetBacktest returns a backtest
func (s *Server) GetBacktest(ctx context.Context, req *pb.GetBacktestRequest) (*pb.GetBacktestResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid backtest id")
	}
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
		Backtests: backtestsToProto(backtests),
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
		Candlesticks: candlesticksToProto(candlesticks),
	}, nil
}

// ListOptimizations returns a list of optimizations
func (s *Server) ListOptimizations(ctx context.Context, req *emptypb.Empty) (*pb.ListOptimizationsResponse, error) {
	optimizations, err := s.handler.ListOptimizations(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListOptimizationsResponse{
		Optimizations: optimizationsToProto(optimizations),
	}, nil
}

// GetOptimization returns an optimization
func (s *Server) GetOptimization(ctx context.Context, req *pb.GetOptimizationRequest) (*pb.GetOptimizationResponse, error) {
	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid optimization id")
	}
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
	valuesMap, err := s.handler.RunIndicator(ctx, req.Name, req.Parameters, candlesticks)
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
	signals, err := s.handler.RunStrategy(ctx, req.Name, req.Parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return &pb.RunStrategyResponse{
		Signals: signalsToProto(signals),
	}, nil
}

// RunOptimization runs an optimization
func (s *Server) RunOptimization(ctx context.Context, req *pb.RunOptimizationRequest) (*pb.RunOptimizationResponse, error) {
	candlesticks := candlesticksToModels(req.Candlesticks)
	backtestParmaters := backtestParametersToModel(req.BacktestParameters)
	// Run optimization
	optimization, err := s.handler.RunOptimization(ctx, req.Name, req.Parameters, backtestParmaters, candlesticks)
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
		Brokers: brokersToProto(brokers),
	}, nil
}

// ListSymbols returns a list of symbols
func (s *Server) ListSymbols(ctx context.Context, req *emptypb.Empty) (*pb.ListSymbolsResponse, error) {
	symbols, err := s.handler.ListSymbols(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListSymbolsResponse{
		Symbols: symbolsToProto(symbols),
	}, nil
}

// ListIntervals returns a list of symbols
func (s *Server) ListIntervals(ctx context.Context, req *emptypb.Empty) (*pb.ListIntervalsResponse, error) {
	intervals, err := s.handler.ListIntervals(ctx)
	if err != nil {
		return nil, err
	}
	return &pb.ListIntervalsResponse{
		Intervals: intervalsToProto(intervals),
	}, nil
}
