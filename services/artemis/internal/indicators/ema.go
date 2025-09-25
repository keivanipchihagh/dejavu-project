package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type EMA struct {
	BaseIndicator[EMAParams]
}

type EMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewEMA() *EMA {
	return &EMA{
		BaseIndicator: BaseIndicator[EMAParams]{
			Id:          "ema",
			Name:        "Exponential Moving Average",
			Acronym:     "EMA",
			Description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "exponential"},
		},
	}
}

func (i *EMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  EMAParams{},
	}
}

func (i *EMA) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[EMAParams](s)
}

// Run calculates the Exponential Moving Average (EMA) for a given set of values
func (i *EMA) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(EMAParams)
	n := len(values)
	if n < params.Period {
		return make([]decimal.Decimal, 0), nil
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

	return ema, nil
}
