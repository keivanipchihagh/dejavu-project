package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Bollinger Bands
// ===========================================================================

type BollingerBandsParams struct {
	Period int     `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
	StdDev float64 `json:"std_dev" validate:"gt=0" min:"0.1" max:"5.0" step:"0.1" default:"2.0"`
}

type BollingerBandsResult struct {
	UpperBand  []decimal.Decimal `json:"upper_band"`
	MiddleBand []decimal.Decimal `json:"middle_band"`
	LowerBand  []decimal.Decimal `json:"lower_band"`
}

type BollingerBands struct {
	models.Indicator
	params BollingerBandsParams
}

func NewBollingerBands(params BollingerBandsParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	bollingerBands := &BollingerBands{
		Indicator: models.Indicator{
			Name:        "Bollinger Bands",
			Acronym:     "BB",
			Description: "Bollinger Bands consist of a middle band (SMA) and upper/lower bands that are standard deviations away from the middle band, indicating volatility and potential support/resistance levels.",
			Category:    "volatility",
			Tags:        []string{"volatility", "support", "resistance", "moving average", "standard deviation"},
		},
		params: params,
	}

	return bollingerBands, nil
}

func (i *BollingerBands) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "boll",
		Name:        "Bollinger Bands",
		Acronym:     "BB",
		Description: "Bollinger Bands consist of a middle band (SMA) and upper/lower bands that are standard deviations away from the middle band, indicating volatility and potential support/resistance levels.",
		Category:    "volatility",
		Tags:        []string{"volatility", "support", "resistance", "moving average", "standard deviation"},
		Parameters:  BollingerBandsParams{},
	}
}

func (i *BollingerBands) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate middle band (SMA)
	middleBand := make([]decimal.Decimal, n-i.params.Period+1)

	// Calculate first SMA
	sum := decimal.Zero
	for j := 0; j < i.params.Period; j++ {
		sum = sum.Add(values[j])
	}
	middleBand[0] = sum.Div(decimal.NewFromInt(int64(i.params.Period)))

	// Calculate subsequent SMAs using sliding window
	for j := i.params.Period; j < n; j++ {
		sum = sum.Add(values[j]).Sub(values[j-i.params.Period])
		middleBand[j-i.params.Period+1] = sum.Div(decimal.NewFromInt(int64(i.params.Period)))
	}

	// Calculate upper and lower bands
	upperBand := make([]decimal.Decimal, len(middleBand))
	lowerBand := make([]decimal.Decimal, len(middleBand))

	for j := 0; j < len(middleBand); j++ {
		// Calculate standard deviation for this window
		startIdx := j
		endIdx := j + i.params.Period
		if endIdx > n {
			endIdx = n
		}

		// Calculate variance
		variance := decimal.Zero
		for k := startIdx; k < endIdx; k++ {
			diff := values[k].Sub(middleBand[j])
			variance = variance.Add(diff.Mul(diff))
		}
		variance = variance.Div(decimal.NewFromInt(int64(endIdx - startIdx)))

		// Calculate standard deviation (approximate using square root)
		stdDev := i.approximateSqrt(variance)

		// Calculate bands
		upperBand[j] = middleBand[j].Add(stdDev.Mul(decimal.NewFromFloat(i.params.StdDev)))
		lowerBand[j] = middleBand[j].Sub(stdDev.Mul(decimal.NewFromFloat(i.params.StdDev)))
	}

	// For simplicity, return the middle band as the main indicator
	// In a real implementation, you might want to return all three components
	return middleBand, nil
}

// approximateSqrt provides an approximation of square root for decimal values
// This is a simplified implementation - in production, you might want to use a more sophisticated method
func (i *BollingerBands) approximateSqrt(value decimal.Decimal) decimal.Decimal {
	// Convert to float64 for sqrt calculation, then back to decimal
	// This is a limitation of the decimal package not having sqrt
	floatVal, _ := value.Float64()
	sqrtVal := math.Sqrt(floatVal)
	return decimal.NewFromFloat(sqrtVal)
}
