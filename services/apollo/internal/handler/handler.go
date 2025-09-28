package handler

import (
	"context"
	"net/http"

	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/dejavu-project/services/apollo/pkg/repositories"
	artemisRepositories "github.com/dejavu-project/services/artemis/pkg/repositories"
)

type Handler struct {
	Mux          *http.ServeMux
	userRepo     repositories.UserRepository
	backtestRepo artemisRepositories.BacktestRepository
	symbolRepo   repositories.SymbolRepository
	brokerRepo   repositories.BrokerRepository
	intervalRepo repositories.IntervalRepository
}

func NewHandler(
	userRepo repositories.UserRepository,
	backtestRepo artemisRepositories.BacktestRepository,
	symbolRepo repositories.SymbolRepository,
	brokerRepo repositories.BrokerRepository,
	intervalRepo repositories.IntervalRepository,
) *Handler {
	return &Handler{
		userRepo:     userRepo,
		backtestRepo: backtestRepo,
		symbolRepo:   symbolRepo,
		brokerRepo:   brokerRepo,
		intervalRepo: intervalRepo,
	}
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
