package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Tema struct {
	BaseIndicator[TemaParams]
}

type TemaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type TemaOutput struct {
	Tema []decimal.Decimal `json:"tema"`
}

func NewTema() *Tema {
	return &Tema{
		BaseIndicator: BaseIndicator[TemaParams]{
			Id:          "tema",
			Name:        "Triple Exponential Moving Average",
			Acronym:     "TEMA",
			Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag while maintaining smoothness.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triple exponential", "low lag"},
		},
	}
}

func (i *Tema) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  TemaParams{},
	}
}

func (i *Tema) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[TemaParams](s)
}

// Run calculates the Triple Exponential Moving Average (TEMA) for a given set of candlesticks
func (i *Tema) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(TemaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := TemaOutput{Tema: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Calculate first EMA
	ema1 := NewEma()
	ema1ResultMap, err := ema1.Run(EmaParams{Period: period, Field: params.Field}, candlesticks)
	if err != nil {
		return nil, err
	}
	ema1Result := ema1ResultMap["ema"]

	// Calculate second EMA on the first EMA result
	// Convert ema1Result to candlesticks format for EMA calculation
	ema1Candlesticks := make([]*hermesModels.CandleStick, len(ema1Result))
	for j, value := range ema1Result {
		ema1Candlesticks[j] = &hermesModels.CandleStick{Close: value}
	}

	ema2 := NewEma()
	ema2ResultMap, err := ema2.Run(EmaParams{Period: period, Field: FieldClose}, ema1Candlesticks)
	if err != nil {
		return nil, err
	}
	ema2Result := ema2ResultMap["ema"]

	// Calculate third EMA on the second EMA result
	// Convert ema2Result to candlesticks format for EMA calculation
	ema2Candlesticks := make([]*hermesModels.CandleStick, len(ema2Result))
	for j, value := range ema2Result {
		ema2Candlesticks[j] = &hermesModels.CandleStick{Close: value}
	}

	ema3 := NewEma()
	ema3ResultMap, err := ema3.Run(EmaParams{Period: period, Field: FieldClose}, ema2Candlesticks)
	if err != nil {
		return nil, err
	}
	ema3Result := ema3ResultMap["ema"]

	// Calculate TEMA: 3 * EMA1 - 3 * EMA2 + EMA3
	tema := make([]decimal.Decimal, len(ema3Result))
	for j := range tema {
		ema1Idx := len(ema1Result) - len(ema3Result) + j
		ema2Idx := len(ema2Result) - len(ema3Result) + j
		tema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(3)).Sub(ema2Result[ema2Idx].Mul(decimal.NewFromInt(3))).Add(ema3Result[j])
	}

	output := TemaOutput{Tema: tema}
	return utils.StructToMap(output), nil
}
