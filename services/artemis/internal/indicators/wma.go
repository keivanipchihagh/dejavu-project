package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type WMA struct {
	BaseIndicator[WMAParams]
}

type WMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewWMA() *WMA {
	return &WMA{
		BaseIndicator: BaseIndicator[WMAParams]{
			Id:          "wma",
			Name:        "Weighted Moving Average",
			Acronym:     "WMA",
			Description: "The Weighted Moving Average (WMA) assigns different weights to data points, with more recent data receiving higher weights, providing a more responsive indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "weighted"},
		},
	}
}

func (i *WMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  WMAParams{},
	}
}

func (i *WMA) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[WMAParams](s)
}

// Run calculates the Weighted Moving Average (WMA) for a given set of values
func (i *WMA) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(WMAParams)
	n := len(values)
	period := params.Period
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
