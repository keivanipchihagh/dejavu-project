package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Triangular Moving Average (TMA)
// ===========================================================================

type TMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type TMA struct {
	models.Indicator
	params TMAParams
}

func NewTMA(params TMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	tma := &TMA{
		Indicator: models.Indicator{
			Name:        "Triangular Moving Average",
			Acronym:     "TMA",
			Description: "The Triangular Moving Average (TMA) applies a triangular weighting to data points, providing a smoother indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triangular"},
		},
		params: params,
	}

	return tma, nil
}

func (i *TMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "tma",
		Name:        "Triangular Moving Average",
		Acronym:     "TMA",
		Description: "The Triangular Moving Average (TMA) applies a triangular weighting to data points, providing a smoother indicator than SMA.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "triangular"},
		Parameters:  TMAParams{},
	}
}

func (i *TMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate triangular weights
	weights := make([]decimal.Decimal, period)
	totalWeight := decimal.Zero

	// Create triangular weights (1, 2, 3, ..., period/2, period/2, ..., 3, 2, 1)
	midPoint := period / 2
	for j := 0; j < period; j++ {
		if j < midPoint {
			weights[j] = decimal.NewFromInt(int64(j + 1))
		} else {
			weights[j] = decimal.NewFromInt(int64(period - j))
		}
		totalWeight = totalWeight.Add(weights[j])
	}

	// Preallocate result slice
	tma := make([]decimal.Decimal, n-period+1)

	// Calculate TMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weightedSum = weightedSum.Add(values[j+k].Mul(weights[k]))
		}
		tma[j] = weightedSum.Div(totalWeight)
	}

	return tma, nil
}
