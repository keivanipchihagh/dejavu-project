package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/internal/optimizaers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type Handler struct {
	candlestickRepo  hermesRepositories.CandleStickRepository
	symbolRepo       repositories.SymbolRepository
	brokerRepo       repositories.BrokerRepository
	intervalRepo     repositories.IntervalRepository
	backtestRepo     repositories.BacktestRepository
	optimizationRepo repositories.OptimizationRepository
	indicatorRepo    repositories.IndicatorRepository
	strategyRepo     repositories.StrategyRepository
	logger           *logrus.Entry
}

func NewHandler(
	candlestickRepo hermesRepositories.CandleStickRepository,
	symbolRepo repositories.SymbolRepository,
	brokerRepo repositories.BrokerRepository,
	intervalRepo repositories.IntervalRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	indicatorRepo repositories.IndicatorRepository,
	strategyRepo repositories.StrategyRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		intervalRepo:     intervalRepo,
		indicatorRepo:    indicatorRepo,
		strategyRepo:     strategyRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

// ListCandlesticks returns a list of candlesticks
func (h *Handler) ListCandlesticks(ctx context.Context, candlestickFilter *pb.CandlestickFilter) ([]hermesModels.CandleStick, error) {
	// Get broker
	brokerId := candlestickFilter.BrokerId
	broker, err := h.brokerRepo.Get(ctx, brokerId)
	if err != nil {
		h.logger.WithField("broker_id", brokerId).Warn("broker not found")
		return nil, pkg.ErrBrokerNotFound
	}
	// Get symbol
	symbolId := candlestickFilter.SymbolId
	symbol, err := h.symbolRepo.Get(ctx, symbolId)
	if err != nil {
		h.logger.WithField("symbol_id", symbolId).Warn("symbol not found")
		return nil, pkg.ErrSymbolNotFound
	}
	// Get interval
	intervalId := candlestickFilter.IntervalId
	interval, err := h.intervalRepo.Get(ctx, intervalId)
	if err != nil {
		h.logger.WithField("interval_id", intervalId).Warn("interval not found")
		return nil, pkg.ErrIntervalNotFound
	}
	// Get candlesticks
	from := candlestickFilter.From
	to := candlestickFilter.To
	candlesticks, err := h.candlestickRepo.List(ctx, broker.Name, symbol.Name, *interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, id string, arguments *structpb.Struct, candlestickFilter *pb.CandlestickFilter) (map[string][]float64, error) {
	// Get indicator
	indicator, ok := indicators.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrIndicatorNotFound.Error())
	}
	// Parse arguments
	parsedArguments, err := indicator.ParseArguments(arguments)
	if err != nil {
		return nil, err
	}
	// Get candlesticks
	candlesticks, err := h.ListCandlesticks(ctx, candlestickFilter)
	if err != nil {
		return nil, err
	}
	// Run indicator
	values, err := indicator.Run(parsedArguments, candlesticks)
	if err != nil {
		return nil, err
	}
	return values, err
}

// RunStrategy runs a strategy
func (h *Handler) RunStrategy(ctx context.Context, id string, arguments *structpb.Struct, candlestickFilter *pb.CandlestickFilter) ([]models.Signal, error) {
	// Get strategy
	strategy, ok := strategies.Registry[id]
	if !ok {
		h.logger.WithField("strategy_id", id).Warn("strategy not found")
		return nil, status.Error(codes.NotFound, pkg.ErrStrategyNotFound.Error())
	}
	// Parse arguments
	parsedArguments, err := strategy.ParseArguments(arguments)
	if err != nil {
		return nil, err
	}
	// Get candlesticks
	candlesticks, err := h.ListCandlesticks(ctx, candlestickFilter)
	if err != nil {
		return nil, err
	}
	// Run indicator
	values, err := strategy.Run(parsedArguments, candlesticks)
	if err != nil {
		return nil, err
	}
	return values, err
}

// GetBacktest returns a backtest
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id)
}

// ListBacktests returns a list of backtests
func (h *Handler) ListBacktests(ctx context.Context) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx)
}

func (h *Handler) RunBacktest(ctx context.Context, id string, parameters *structpb.Struct, BacktestConfigs *models.BacktestConfigs, candlestickFilter *pb.CandlestickFilter) (*models.Backtest, error) {
	// Run strategy
	signals, err := h.RunStrategy(ctx, id, parameters, candlestickFilter)
	if err != nil {
		return nil, err
	}
	// Create backtest module
	backtestModule, err := backtest.NewBacktestModule(BacktestConfigs)
	if err != nil {
		return nil, err
	}
	// Run backtest
	backtest, err := backtestModule.Run(signals)
	if err != nil {
		return nil, err
	}
	// Save backtest
	err = h.backtestRepo.Create(ctx, *backtest)
	if err != nil {
		return nil, err
	}
	return backtest, nil
}

// GetOptimization returns an optimization
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id)
}

// ListOptimizations returns a list of optimizations
func (h *Handler) ListOptimizations(ctx context.Context) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx)
}

// ListIndicators returns a list of indicators
func (h *Handler) ListIndicators(ctx context.Context) ([]models.Indicator, error) {
	return h.indicatorRepo.List(ctx)
}

// ListStrategies returns a list of strategies
func (h *Handler) ListStrategies(ctx context.Context) ([]models.Strategy, error) {
	return h.strategyRepo.List(ctx)
}

// RunOptimization runs an optimization
func (h *Handler) RunOptimization(ctx context.Context, id string, parameters map[string]*structpb.ListValue, backtestConfigs *models.BacktestConfigs, candlestickFilter *pb.CandlestickFilter) (*models.Optimization, error) {
	// Get strategy
	strategy, ok := strategies.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrStrategyNotFound.Error())
	}
	// Get candlesticks
	candlesticks, err := h.ListCandlesticks(ctx, candlestickFilter)
	if err != nil {
		return nil, err
	}
	// Run optimization
	optimizer, err := optimizaers.NewGridSearch(backtestConfigs)
	if err != nil {
		return nil, err
	}
	parametersGrid := optimizaers.GetParameterGrid(parameters)
	optimization, err := optimizer.Run(strategy, parametersGrid, candlesticks)
	if err != nil {
		return nil, err
	}
	// Save optimization
	err = h.optimizationRepo.Create(ctx, *optimization)
	if err != nil {
		return nil, err
	}
	return optimization, nil
}

// ListBrokers returns a list of brokers
func (h *Handler) ListBrokers(ctx context.Context) ([]models.Broker, error) {
	return h.brokerRepo.List(ctx)
}

// ListSymbols returns a list of symbols
func (h *Handler) ListSymbols(ctx context.Context) ([]models.Symbol, error) {
	symbols, err := h.symbolRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return symbols, nil
}

// ListIntervals returns a list of intervals
func (h *Handler) ListIntervals(ctx context.Context) ([]models.Interval, error) {
	intervals, err := h.intervalRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return intervals, nil
}
