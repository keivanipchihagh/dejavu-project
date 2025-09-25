package handlers

import (
	"context"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	candlestickRepo  hermesRepositories.CandleStickRepo
	symbolRepo       hermesRepositories.SymbolRepo
	brokerRepo       hermesRepositories.BrokerRepo
	backtestRepo     repositories.BacktestRepo
	optimizationRepo repositories.OptimizationRepo
	logger           *logrus.Entry
}

// NewHandler creates a new candlesticks module.
func NewHandler(
	candlestickRepo hermesRepositories.CandleStickRepo,
	symbolRepo hermesRepositories.SymbolRepo,
	brokerRepo hermesRepositories.BrokerRepo,
	backtestRepo repositories.BacktestRepo,
	optimizationRepo repositories.OptimizationRepo,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

// ListBrokers returns a list of brokers
func (h *Handler) ListBrokers(ctx context.Context) ([]hermesModels.Broker, error) {
	return h.brokerRepo.List(ctx)
}

// ListSymbols returns a list of symbols
func (h *Handler) ListSymbols(ctx context.Context) ([]hermesModels.Symbol, error) {
	symbols, err := h.symbolRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	return symbols, nil
}

// GetOptimization returns an optimization
func (h *Handler) GetOptimization(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	return h.optimizationRepo.Get(ctx, id)
}

// ListOptimizations returns a list of optimizations
func (h *Handler) ListOptimizations(ctx context.Context) ([]models.Optimization, error) {
	return h.optimizationRepo.List(ctx)
}

// GetBacktest returns a backtest information
func (h *Handler) GetBacktest(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	return h.backtestRepo.Get(ctx, id)
}

// GetCandlesticks returns a list of candlesticks
func (h *Handler) GetCandlesticks(ctx context.Context, brokerId, symbolId int32, interval string, from, to int64) ([]hermesModels.CandleStick, error) {
	// Get broker
	broker, err := h.brokerRepo.Get(ctx, brokerId)
	if err != nil {
		return nil, err
	}
	// Get symbol
	symbol, err := h.symbolRepo.Get(ctx, symbolId)
	if err != nil {
		return nil, err
	}
	// Get candlesticks
	if to == 0 {
		to = time.Now().UTC().Unix()
	}
	candlesticks, err := h.candlestickRepo.List(ctx, broker.Name, symbol.Name, interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}
