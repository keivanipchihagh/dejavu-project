package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListIndicators returns a list of indicators
func (h *Handler) ListIndicators(ctx context.Context) ([]models.Indicator, error) {
	return indicators.ListIndicators(), nil
}

// GetIndicator returns an indicator by id
func (h *Handler) GetIndicator(ctx context.Context, id string) (*models.Indicator, error) {
	indicator, err := indicators.GetIndicator(id)
	if err != nil {
		return nil, err
	}
	return indicator, nil
}

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	output, err := indicators.Run(id, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return output, err
}
