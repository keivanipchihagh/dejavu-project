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
	wishlistRepo     repositories.WishlistRepository
	logger           *logrus.Entry
}

func NewHandler(
	candlestickRepo repositories.CandleStickRepository,
	symbolRepo repositories.SymbolRepository,
	brokerRepo repositories.BrokerRepository,
	intervalRepo repositories.IntervalRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	wishlistRepo repositories.WishlistRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		intervalRepo:     intervalRepo,
		wishlistRepo:     wishlistRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

// ListSymbols returns a list of symbols
func (h *Handler) ListSymbols(ctx context.Context) ([]models.Symbol, error) {
	return h.symbolRepo.List(ctx)
}

// ListStrategies returns a list of strategies
func (h *Handler) ListStrategies(ctx context.Context) ([]models.Strategy, error) {
	return strategies.ListStrategies(), nil
}

// RunStrategy runs a strategy
func (h *Handler) RunStrategy(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	signals, err := strategies.Run(id, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return signals, err
}

// RunOptimization runs an optimization
func (h *Handler) RunOptimization(ctx context.Context, strategyId string, parameters map[string]*structpb.ListValue, backtestParmaters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Optimization, error) {
	// Get strategy
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	// Run optimization
	optimizer, err := optimizers.NewGridSearch(backtestParmaters)
	if err != nil {
		return nil, err
	}
	parametersGrid := optimizers.GetParametersGrid(parameters)
	optimization, err := optimizer.Run(strategy.Runner, parametersGrid, candlesticks)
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

// ListOptimizations returns a list of optimizations
func (h *Handler) ListOptimizations(ctx context.Context) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx)
}

// GetOptimization returns an optimization
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id)
}

// ListBrokers returns a list of brokers
func (h *Handler) ListBrokers(ctx context.Context) ([]models.Broker, error) {
	return h.brokerRepo.List(ctx)
}

// GetBacktest returns a backtest
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id)
}

// ListBacktests returns a list of backtests
func (h *Handler) ListBacktests(ctx context.Context) ([]models.Backtest, error) {
	return h.backtestRepo.List(ctx)
}

// RunBacktest runs a backtest
func (h *Handler) RunBacktest(ctx context.Context, strategyId string, parameters *structpb.Struct, backtestParameters models.BacktestParameters, candlesticks []models.CandleStick) (*models.Backtest, error) {
	// Look up strategy and attach to parameters
	strategy, ok := strategies.Registry[strategyId]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	backtestParameters.Strategy = strategy.BaseStrategy
	// Run strategy
	signals, err := h.RunStrategy(ctx, strategyId, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	// Create backtest module
	backtestModule, err := backtest.NewBacktestModule(backtestParameters)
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

// ListIntervals returns a list of intervals
func (h *Handler) ListIntervals(ctx context.Context) ([]models.Interval, error) {
	return h.intervalRepo.List(ctx)
}

// ListIndicators returns a list of indicators
func (h *Handler) ListIndicators(ctx context.Context) ([]models.Indicator, error) {
	return indicators.ListIndicators(), nil
}

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	output, err := indicators.Run(id, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return output, err
}

// CreateWishlist creates a new wishlist entry
func (h *Handler) CreateWishlist(ctx context.Context, wishlist models.Wishlist) error {
	return h.wishlistRepo.Create(ctx, wishlist)
}
