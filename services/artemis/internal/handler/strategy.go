package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListStrategies returns a list of strategies
func (h *Handler) ListStrategies(ctx context.Context) []models.Strategy {
	Strategies := make([]models.Strategy, 0, len(strategies.Registry))
	for _, strategy := range strategies.Registry {
		Strategies = append(Strategies, strategy.BaseStrategy)
	}
	return Strategies
}

// RunStrategy runs a strategy
func (h *Handler) RunStrategy(ctx context.Context, name string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	signals, err := strategies.Run(name, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return signals, err
}
