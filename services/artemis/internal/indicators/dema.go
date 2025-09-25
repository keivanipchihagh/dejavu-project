package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Double Exponential Moving Average (DEMA)
// ===========================================================================

type DEMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type DEMA struct {
	models.Indicator
	params DEMAParams
}

func NewDEMA(params DEMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	dema := &DEMA{
		Indicator: models.Indicator{
			Name:        "Double Exponential Moving Average",
			Acronym:     "DEMA",
			Description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice, providing a more responsive trend indicator.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "double exponential", "low lag"},
		},
		params: params,
	}

	return dema, nil
}

func (i *DEMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "dema",
		Name:        "Double Exponential Moving Average",
		Acronym:     "DEMA",
		Description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice, providing a more responsive trend indicator.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "double exponential", "low lag"},
		Parameters:  DEMAParams{},
	}
}

func (i *DEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate first EMA
	ema1, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema1Result, err := ema1.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate second EMA on the first EMA result
	ema2, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema2Result, err := ema2.Calculate(ema1Result)
	if err != nil {
		return nil, err
	}

	// Calculate DEMA: 2 * EMA1 - EMA2
	dema := make([]decimal.Decimal, len(ema2Result))
	for j := range dema {
		ema1Idx := len(ema1Result) - len(ema2Result) + j
		dema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(2)).Sub(ema2Result[j])
	}

	return dema, nil
}
