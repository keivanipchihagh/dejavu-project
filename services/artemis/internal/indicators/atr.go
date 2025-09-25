package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type ATR struct {
	BaseIndicator[ATRParams]
}

type ATRParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"14"`
}

func NewATR() *ATR {
	return &ATR{
		BaseIndicator: BaseIndicator[ATRParams]{
			Id:          "atr",
			Name:        "Average True Range",
			Acronym:     "ATR",
			Description: "The Average True Range (ATR) measures market volatility by decomposing the entire range of an asset price for that period, providing insight into the degree of price volatility.",
			Category:    "volatility",
			Tags:        []string{"volatility", "range", "trend"},
		},
	}
}

func (i *ATR) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  ATRParams{},
	}
}

func (i *ATR) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[ATRParams](s)
}

// Run calculates the Average True Range (ATR) for a given set of values
func (i *ATR) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(ATRParams)
	n := len(values)
	if n < params.Period+1 {
		return make([]decimal.Decimal, 0), nil
	}

	// For simplicity, we'll calculate True Range as the absolute difference between consecutive prices
	// In a real implementation, you would use: max(high-low, |high-prev_close|, |low-prev_close|)
	trueRanges := make([]decimal.Decimal, n-1)
	for j := 0; j < n-1; j++ {
		trueRanges[j] = values[j+1].Sub(values[j]).Abs()
	}

	// Preallocate result slice
	atr := make([]decimal.Decimal, n-params.Period)

	// Calculate initial ATR as SMA of first 'period' true ranges
	sum := decimal.Zero
	for j := 0; j < params.Period; j++ {
		sum = sum.Add(trueRanges[j])
	}
	atr[0] = sum.Div(decimal.NewFromInt(int64(params.Period)))

	// Calculate subsequent ATR values using Wilder's smoothing
	for j := params.Period; j < n-1; j++ {
		idx := j - params.Period + 1

		// Apply Wilder's smoothing: (prev * (period-1) + current) / period
		prevATR := atr[idx-1].Mul(decimal.NewFromInt(int64(params.Period - 1)))
		currentTR := trueRanges[j]

		atr[idx] = prevATR.Add(currentTR).Div(decimal.NewFromInt(int64(params.Period)))
	}

	return atr, nil
}
