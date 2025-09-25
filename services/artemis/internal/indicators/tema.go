package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type TEMA struct {
	BaseIndicator[TEMAParams]
}

type TEMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewTEMA() *TEMA {
	return &TEMA{
		BaseIndicator: BaseIndicator[TEMAParams]{
			Id:          "tema",
			Name:        "Triple Exponential Moving Average",
			Acronym:     "TEMA",
			Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag while maintaining smoothness.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triple exponential", "low lag"},
		},
	}
}

func (i *TEMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  TEMAParams{},
	}
}

func (i *TEMA) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[TEMAParams](s)
}

// Run calculates the Triple Exponential Moving Average (TEMA) for a given set of values
func (i *TEMA) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(TEMAParams)
	n := len(values)
	period := params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate first EMA
	ema1 := NewEMA()
	ema1Result, err := ema1.Run(EMAParams{Period: period}, values)
	if err != nil {
		return nil, err
	}

	// Calculate second EMA on the first EMA result
	ema2 := NewEMA()
	ema2Result, err := ema2.Run(EMAParams{Period: period}, ema1Result)
	if err != nil {
		return nil, err
	}

	// Calculate third EMA on the second EMA result
	ema3 := NewEMA()
	ema3Result, err := ema3.Run(EMAParams{Period: period}, ema2Result)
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
