package handler

import (
	"github.com/dejavu-project/services/artemis/pkg/repositories"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	candlestickRepo  repositories.CandleStickRepository
	marketRepo       repositories.MarketRepository
	brokerRepo       repositories.BrokerRepository
	timeframeRepo    repositories.TimeframeRepository
	backtestRepo     repositories.BacktestRepository
	optimizationRepo repositories.OptimizationRepository
	walkForwardRepo  repositories.WalkForwardRepository
	wishlistRepo     repositories.WishlistRepository
	newsletterRepo   repositories.NewsletterRepository
	userRepo         repositories.UserRepository
	alertRepo        repositories.AlertRepository
	logger           *logrus.Entry
}

func NewHandler(
	candlestickRepo repositories.CandleStickRepository,
	marketRepo repositories.MarketRepository,
	brokerRepo repositories.BrokerRepository,
	timeframeRepo repositories.TimeframeRepository,
	backtestRepo repositories.BacktestRepository,
	optimizationRepo repositories.OptimizationRepository,
	walkForwardRepo repositories.WalkForwardRepository,
	wishlistRepo repositories.WishlistRepository,
	newsletterRepo repositories.NewsletterRepository,
	userRepo repositories.UserRepository,
	alertRepo repositories.AlertRepository,
) *Handler {
	return &Handler{
		candlestickRepo:  candlestickRepo,
		marketRepo:       marketRepo,
		brokerRepo:       brokerRepo,
		backtestRepo:     backtestRepo,
		optimizationRepo: optimizationRepo,
		walkForwardRepo:  walkForwardRepo,
		timeframeRepo:    timeframeRepo,
		wishlistRepo:     wishlistRepo,
		newsletterRepo:   newsletterRepo,
		userRepo:         userRepo,
		alertRepo:        alertRepo,
		logger:           logrus.WithField("module", "handlers"),
	}
}
