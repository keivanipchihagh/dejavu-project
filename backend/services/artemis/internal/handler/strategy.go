package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListStrategies returns a list of strategies
func (h *Handler) ListStrategies(ctx context.Context) ([]models.Strategy, error) {
	return strategies.ListStrategies(), nil
}

// GetStrategy returns a strategy by id
func (h *Handler) GetStrategy(ctx context.Context, id string) (*models.Strategy, error) {
	strategy, err := strategies.GetStrategy(id)
	if err != nil {
		return nil, err
	}
	return strategy, nil
}

// RunStrategy runs a strategy
func (h *Handler) RunStrategy(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	signals, err := strategies.Run(id, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return signals, err
}
