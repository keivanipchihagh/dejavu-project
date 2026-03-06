package handler

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListIndicators returns a list of indicators
func (h *Handler) ListIndicators(ctx context.Context) []models.Indicator {
	Indicators := make([]models.Indicator, 0, len(indicators.Registry))
	for _, indicator := range indicators.Registry {
		Indicators = append(Indicators, indicator.BaseIndicator)
	}
	return Indicators
}

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, name string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	output, err := indicators.Run(name, parameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return output, err
}
