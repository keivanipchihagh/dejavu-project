package handlers

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

// ListIndicators returns a list of indicators
func (h *Handler) ListIndicators(ctx context.Context) ([]models.Indicator, error) {

	inds := []models.Indicator{}
	for _, indicator := range indicators.Registry {
		inds = append(inds, indicator.Metadata())
	}

	return inds, nil
}

// RunIndicator runs an indicator
func (h *Handler) RunIndicator(ctx context.Context, id string, candlesticks []*hermesModels.CandleStick, parameters *structpb.Struct) (map[string][]decimal.Decimal, error) {

	indicator, ok := indicators.Registry[id]
	if !ok {
		return nil, status.Error(codes.NotFound, pkg.ErrIndicatorNotFound.Error())
	}

	// Parse the parameters first
	parsedParams, err := indicator.ParseParams(parameters)
	if err != nil {
		return nil, err
	}

	values, err := indicator.Run(parsedParams, candlesticks)
	if err != nil {
		return nil, err
	}
	return values, err
}
