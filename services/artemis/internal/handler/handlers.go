package handlers

import (
	"context"

	apolloRepositories "github.com/dejavu-project/services/apollo/pkg/repositories"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	hermesRepositories "github.com/dejavu-project/services/hermes/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	candlestickRepo  hermesRepositories.CandleStickRepository
	symbolRepo       apolloRepositories.SymbolRepository
	brokerRepo       apolloRepositories.BrokerRepository
	backtestRepo     repositories.BacktestRepository
	optimizationRepo repositories.OptimizationRepository
	intervalRepo     apolloRepositories.IntervalRepository
	logger           *logrus.Entry
}

// NewHandler creates a new candlesticks module.
func NewHandler(
	candlestickRepo hermesRepositories.CandleStickRepository,
	symbolRepo apolloRepositories.SymbolRepository,
	brokerRepo apolloRepositories.BrokerRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	intervalRepo apolloRepositories.IntervalRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		symbolRepo:       symbolRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		intervalRepo:     intervalRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}

// GetCandlesticks returns a list of candlesticks
func (h *Handler) GetCandlesticks(ctx context.Context, brokerId, symbolId int32, intervalId string, from, to int64) ([]hermesModels.CandleStick, error) {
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
	// Get interval
	interval, err := h.intervalRepo.Get(ctx, intervalId)
	if err != nil {
		return nil, err
	}

	candlesticks, err := h.candlestickRepo.List(ctx, broker.Name, symbol.Name, interval, from, to)
	if err != nil {
		return nil, err
	}
	return candlesticks, nil
}

func (h *Handler) ListStrategies(ctx context.Context) ([]models.Strategy, error) {
	return nil, nil
}
