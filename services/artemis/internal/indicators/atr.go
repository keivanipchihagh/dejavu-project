package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Average True Range (ATR)
// ===========================================================================

type ATRParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"14"`
}

type ATR struct {
	models.Indicator
	params ATRParams
}

func NewATR(params ATRParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	atr := &ATR{
		Indicator: models.Indicator{
			Name:        "Average True Range",
			Acronym:     "ATR",
			Description: "The Average True Range (ATR) measures market volatility by decomposing the entire range of an asset price for that period, providing insight into the degree of price volatility.",
			Category:    "volatility",
			Tags:        []string{"volatility", "range", "trend"},
		},
		params: params,
	}

	return atr, nil
}

func (i *ATR) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "atr",
		Name:        "Average True Range",
		Acronym:     "ATR",
		Description: "The Average True Range (ATR) measures market volatility by decomposing the entire range of an asset price for that period, providing insight into the degree of price volatility.",
		Category:    "volatility",
		Tags:        []string{"volatility", "range", "trend"},
		Parameters:  ATRParams{},
	}
}

func (i *ATR) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period+1 {
		return make([]decimal.Decimal, 0), nil
	}

	// For simplicity, we'll calculate True Range as the absolute difference between consecutive prices
	// In a real implementation, you would use: max(high-low, |high-prev_close|, |low-prev_close|)
	trueRanges := make([]decimal.Decimal, n-1)
	for j := 0; j < n-1; j++ {
		trueRanges[j] = values[j+1].Sub(values[j]).Abs()
	}

	// Preallocate result slice
	atr := make([]decimal.Decimal, n-i.params.Period)

	// Calculate initial ATR as SMA of first 'period' true ranges
	sum := decimal.Zero
	for j := 0; j < i.params.Period; j++ {
		sum = sum.Add(trueRanges[j])
	}
	atr[0] = sum.Div(decimal.NewFromInt(int64(i.params.Period)))

	// Calculate subsequent ATR values using Wilder's smoothing
	for j := i.params.Period; j < n-1; j++ {
		idx := j - i.params.Period + 1

		// Apply Wilder's smoothing: (prev * (period-1) + current) / period
		prevATR := atr[idx-1].Mul(decimal.NewFromInt(int64(i.params.Period - 1)))
		currentTR := trueRanges[j]

		atr[idx] = prevATR.Add(currentTR).Div(decimal.NewFromInt(int64(i.params.Period)))
	}

	return atr, nil
}
