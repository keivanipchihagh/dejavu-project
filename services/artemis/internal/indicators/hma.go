package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type HMA struct {
	BaseIndicator[HMAParams]
}

type HMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewHMA() *HMA {
	return &HMA{
		BaseIndicator: BaseIndicator[HMAParams]{
			Id:          "hma",
			Name:        "Hull Moving Average",
			Acronym:     "HMA",
			Description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "hull", "low lag"},
		},
	}
}

func (i *HMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  HMAParams{},
	}
}

func (i *HMA) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[HMAParams](s)
}

// Run calculates the Hull Moving Average (HMA) for a given set of values
func (i *HMA) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(HMAParams)
	n := len(values)
	period := params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate WMA with period/2
	halfPeriod := period / 2
	if halfPeriod < 1 {
		halfPeriod = 1
	}

	wmaHalf := NewWMA()

	wmaHalfResult, err := wmaHalf.Run(WMAParams{Period: halfPeriod}, values)
	if err != nil {
		return nil, err
	}

	// Calculate WMA with full period
	wmaFull := NewWMA()

	wmaFullResult, err := wmaFull.Run(WMAParams{Period: period}, values)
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

	wmaSqrt := NewWMA()

	return wmaSqrt.Run(WMAParams{Period: sqrtPeriod}, rawHMA)
}
