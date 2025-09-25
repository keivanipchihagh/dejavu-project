package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Ema struct {
	BaseIndicator[EmaParams]
}

type EmaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type EmaOutput struct {
	Ema []decimal.Decimal `json:"ema"`
}

func NewEma() *Ema {
	return &Ema{
		BaseIndicator: BaseIndicator[EmaParams]{
			Id:          "ema",
			Name:        "Exponential Moving Average",
			Acronym:     "EMA",
			Description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "exponential"},
		},
	}
}

func (i *Ema) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  EmaParams{},
	}
}

func (i *Ema) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[EmaParams](s)
}

// Run calculates the Exponential Moving Average (EMA) for a given set of candlesticks
func (i *Ema) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(EmaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	if n < params.Period {
		output := EmaOutput{Ema: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Preallocate result slice: one EMA per position after the initial window.
	ema := make([]decimal.Decimal, n-params.Period+1)

	// Initialize the first EMA value as a simple average of the first window.
	sum := decimal.Zero
	for j := 0; j < params.Period; j++ {
		sum = sum.Add(values[j])
	}
	ema[0] = sum.Div(decimal.NewFromInt(int64(params.Period)))

	// Smoothing factor
	alpha := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(params.Period)).Add(decimal.NewFromInt(1)))

	// Compute EMA for the rest of the values
	for iVal := params.Period; iVal < n; iVal++ {
		idx := iVal - params.Period + 1
		ema[idx] = alpha.Mul(values[iVal]).Add(decimal.NewFromInt(1).Sub(alpha).Mul(ema[idx-1]))
	}

	output := EmaOutput{Ema: ema}
	return utils.StructToMap(output), nil
}
