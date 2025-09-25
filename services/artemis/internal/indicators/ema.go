package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Exponential Moving Average (EMA)
// ===========================================================================

type EMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type EMA struct {
	models.Indicator
	params EMAParams
}

func NewEMA(params EMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	ema := &EMA{
		Indicator: models.Indicator{
			Name:        "Exponential Moving Average",
			Acronym:     "EMA",
			Description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "exponential"},
		},
		params: params,
	}

	return ema, nil
}

func (i *EMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "ema",
		Name:        "Exponential Moving Average",
		Acronym:     "EMA",
		Description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "exponential"},
		Parameters:  EMAParams{},
	}
}

func (i *EMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice: one EMA per position after the initial window.
	ema := make([]decimal.Decimal, n-i.params.Period+1)

	// Initialize the first EMA value as a simple average of the first window.
	sum := decimal.Zero
	for j := 0; j < i.params.Period; j++ {
		sum = sum.Add(values[j])
	}
	ema[0] = sum.Div(decimal.NewFromInt(int64(i.params.Period)))

	// Smoothing factor
	alpha := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(i.params.Period)).Add(decimal.NewFromInt(1)))

	// Compute EMA for the rest of the values
	for iVal := i.params.Period; iVal < n; iVal++ {
		idx := iVal - i.params.Period + 1
		ema[idx] = alpha.Mul(values[iVal]).Add(decimal.NewFromInt(1).Sub(alpha).Mul(ema[idx-1]))
	}

	return ema, nil
}
