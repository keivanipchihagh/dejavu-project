package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Dema struct {
	BaseIndicator[DemaParams]
}

type DemaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type DemaOutput struct {
	Dema []decimal.Decimal `json:"dema"`
}

func NewDema() *Dema {
	return &Dema{
		BaseIndicator: BaseIndicator[DemaParams]{
			Id:          "dema",
			Name:        "Double Exponential Moving Average",
			Acronym:     "DEMA",
			Description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice, providing a more responsive trend indicator.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "double exponential", "low lag"},
		},
	}
}

func (i *Dema) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  DemaParams{},
	}
}

func (i *Dema) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[DemaParams](s)
}

// Run calculates the Double Exponential Moving Average (DEMA) for a given set of candlesticks
func (i *Dema) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(DemaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := DemaOutput{Dema: make([]decimal.Decimal, 0)}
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

	// Calculate DEMA: 2 * EMA1 - EMA2
	dema := make([]decimal.Decimal, len(ema2Result))
	for j := range dema {
		ema1Idx := len(ema1Result) - len(ema2Result) + j
		dema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(2)).Sub(ema2Result[j])
	}

	output := DemaOutput{Dema: dema}
	return utils.StructToMap(output), nil
}
