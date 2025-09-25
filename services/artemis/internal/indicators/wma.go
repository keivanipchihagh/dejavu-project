package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Weighted Moving Average (WMA)
// ===========================================================================

type WMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type WMA struct {
	models.Indicator
	params WMAParams
}

func NewWMA(params WMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	wma := &WMA{
		Indicator: models.Indicator{
			Name:        "Weighted Moving Average",
			Acronym:     "WMA",
			Description: "The Weighted Moving Average (WMA) assigns different weights to data points, with more recent data receiving higher weights, providing a more responsive indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "weighted"},
		},
		params: params,
	}

	return wma, nil
}

func (i *WMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "wma",
		Name:        "Weighted Moving Average",
		Acronym:     "WMA",
		Description: "The Weighted Moving Average (WMA) assigns different weights to data points, with more recent data receiving higher weights, providing a more responsive indicator than SMA.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "weighted"},
		Parameters:  WMAParams{},
	}
}

func (i *WMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	wma := make([]decimal.Decimal, n-period+1)

	// Calculate weights
	weightSum := decimal.Zero
	for j := 1; j <= period; j++ {
		weightSum = weightSum.Add(decimal.NewFromInt(int64(j)))
	}

	// Calculate WMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weight := decimal.NewFromInt(int64(k + 1))
			weightedSum = weightedSum.Add(values[j+k].Mul(weight))
		}
		wma[j] = weightedSum.Div(weightSum)
	}

	return wma, nil
}
