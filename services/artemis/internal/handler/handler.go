package handler

import (
	"context"

	pb "github.com/dejavu-project/services/artemis/api/proto/src/go"
	"github.com/dejavu-project/services/artemis/internal/backtest"
	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/internal/optimizers"
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type Handler struct {
	candlestickRepo  repositories.CandleStickRepository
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
	candlestickRepo repositories.CandleStickRepository,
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
func (h *Handler) ListCandlesticks(ctx context.Context, candlestickSelector *pb.CandlestickSelector) ([]models.CandleStick, error) {
	// Get broker
	brokerId := candlestickSelector.BrokerId
	broker, err := h.brokerRepo.Get(ctx, brokerId)
	if err != nil {
		return nil, status.Error(codes.NotFound, pkg.ErrBrokerNotFound.Error())
	}
	// Get symbol
	symbolId := candlestickSelector.SymbolId
	symbol, err := h.symbolRepo.Get(ctx, symbolId)
	if err != nil {
		return nil, status.Error(codes.NotFound, pkg.ErrSymbolNotFound.Error())
	}
	// Get interval
	intervalId := candlestickSelector.IntervalId
	interval, err := h.intervalRepo.Get(ctx, intervalId)
	if err != nil {
		return nil, status.Error(codes.NotFound, pkg.ErrIntervalNotFound.Error())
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

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	// Get indicator
	indicator, ok := indicators.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrIndicatorNotFound.Error())
	}
	// Parse parameters
	parsedParameters, err := indicator.ParseParameters(parameters)
	if err != nil {
		return nil, err
	}
	// Run indicator
	values, err := indicator.Run(parsedParameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return values, err
}

// RunStrategy runs a strategy
func (h *Handler) RunStrategy(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	// Get strategy
	strategy, ok := strategies.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrStrategyNotFound.Error())
	}
	// Parse parameters
	parsedParameters, err := strategy.ParseParameters(parameters)
	if err != nil {
		return nil, err
	}
	// Run indicator
	values, err := strategy.Run(parsedParameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return values, err
}

// GetBacktest returns a backtest
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	backtest, err := h.backtestRepo.Get(ctx, id)
	if err != nil {
		return nil, status.Error(codes.NotFound, pkg.ErrBacktestNotFound.Error())
	}
	return backtest, nil
}

// ListBacktests returns a list of backtests
func (h *Handler) ListBacktests(ctx context.Context) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx)
}

func (h *Handler) RunBacktest(ctx context.Context, id string, parameters *structpb.Struct, capital float64, commissionPtc float64, candlesticks []models.CandleStick) (*models.Backtest, error) {
	// Run strategy
	signals, err := h.RunStrategy(ctx, id, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	// Create backtest module
	backtestModule, err := backtest.NewBacktestModule(capital, commissionPtc)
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
	optimization, err := h.optimizationRepo.Get(ctx, id)
	if err != nil {
		return nil, status.Error(codes.NotFound, pkg.ErrOptimizationNotFound.Error())
	}
	return optimization, nil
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
func (h *Handler) RunOptimization(ctx context.Context, id string, parameters map[string]*structpb.ListValue, capital float64, commissionPtc float64, candlesticks []models.CandleStick) (*models.Optimization, error) {
	// Get strategy
	strategy, ok := strategies.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrStrategyNotFound.Error())
	}
	// Run optimization
	optimizer, err := optimizers.NewGridSearch(capital, commissionPtc)
	if err != nil {
		return nil, err
	}
	parametersGrid := optimizers.GetParametersGrid(parameters)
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
