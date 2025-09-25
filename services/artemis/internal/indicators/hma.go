package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Hull Moving Average (HMA)
// ===========================================================================

type HMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type HMA struct {
	models.Indicator
	params HMAParams
}

func NewHMA(params HMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	hma := &HMA{
		Indicator: models.Indicator{
			Name:        "Hull Moving Average",
			Acronym:     "HMA",
			Description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "hull", "low lag"},
		},
		params: params,
	}

	return hma, nil
}

func (i *HMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "hma",
		Name:        "Hull Moving Average",
		Acronym:     "HMA",
		Description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "hull", "low lag"},
		Parameters:  HMAParams{},
	}
}

func (i *HMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate WMA with period/2
	halfPeriod := period / 2
	if halfPeriod < 1 {
		halfPeriod = 1
	}

	wmaHalf, err := NewWMA(WMAParams{Period: halfPeriod})
	if err != nil {
		return nil, err
	}

	wmaHalfResult, err := wmaHalf.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate WMA with full period
	wmaFull, err := NewWMA(WMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	wmaFullResult, err := wmaFull.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate raw HMA: 2 * WMA(period/2) - WMA(period)
	rawHMA := make([]decimal.Decimal, len(wmaHalfResult))
	for j := range rawHMA {
		if j < len(wmaFullResult) {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2)).Sub(wmaFullResult[j])
		} else {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2))
		}
	}

	// Calculate final HMA using WMA with sqrt(period)
	sqrtPeriod := int(math.Sqrt(float64(period)))
	if sqrtPeriod < 1 {
		sqrtPeriod = 1
	}

	wmaSqrt, err := NewWMA(WMAParams{Period: sqrtPeriod})
	if err != nil {
		return nil, err
	}

	return wmaSqrt.Calculate(rawHMA)
}
