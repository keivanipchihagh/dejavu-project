package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Triple Exponential Moving Average (TEMA)
// ===========================================================================

type TEMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type TEMA struct {
	models.Indicator
	params TEMAParams
}

func NewTEMA(params TEMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	tema := &TEMA{
		Indicator: models.Indicator{
			Name:        "Triple Exponential Moving Average",
			Acronym:     "TEMA",
			Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag while maintaining smoothness.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triple exponential", "low lag"},
		},
		params: params,
	}

	return tema, nil
}

func (i *TEMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "tema",
		Name:        "Triple Exponential Moving Average",
		Acronym:     "TEMA",
		Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag while maintaining smoothness.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "triple exponential", "low lag"},
		Parameters:  TEMAParams{},
	}
}

func (i *TEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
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

	// Calculate third EMA on the second EMA result
	ema3, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema3Result, err := ema3.Calculate(ema2Result)
	if err != nil {
		return nil, err
	}

	// Calculate TEMA: 3 * EMA1 - 3 * EMA2 + EMA3
	tema := make([]decimal.Decimal, len(ema3Result))
	for j := range tema {
		ema1Idx := len(ema1Result) - len(ema3Result) + j
		ema2Idx := len(ema2Result) - len(ema3Result) + j
		tema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(3)).Sub(ema2Result[ema2Idx].Mul(decimal.NewFromInt(3))).Add(ema3Result[j])
	}

	return tema, nil
}
