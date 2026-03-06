package handler

import (
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/sirupsen/logrus"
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
