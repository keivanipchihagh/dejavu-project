package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Commodity Channel Index (CCI)
// ===========================================================================

type CCIParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type CCI struct {
	models.Indicator
	params CCIParams
}

func NewCCI(params CCIParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	cci := &CCI{
		Indicator: models.Indicator{
			Name:        "Commodity Channel Index",
			Acronym:     "CCI",
			Description: "The Commodity Channel Index (CCI) measures the current price level relative to an average price level over a given time period, identifying cyclical trends and overbought/oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold", "cyclical"},
		},
		params: params,
	}

	return cci, nil
}

func (i *CCI) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "cci",
		Name:        "Commodity Channel Index",
		Acronym:     "CCI",
		Description: "The Commodity Channel Index (CCI) measures the current price level relative to an average price level over a given time period, identifying cyclical trends and overbought/oversold conditions.",
		Category:    "momentum",
		Tags:        []string{"momentum", "oscillator", "overbought", "oversold", "cyclical"},
		Parameters:  CCIParams{},
	}
}

func (i *CCI) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	cci := make([]decimal.Decimal, n-i.params.Period+1)

	// Calculate CCI for each period
	for j := 0; j <= n-i.params.Period; j++ {
		// Calculate typical price (TP) for the current window
		// For simplicity, we'll use the price values directly as typical prices
		// In a real implementation, you might want to use (High + Low + Close) / 3
		window := values[j : j+i.params.Period]

		// Calculate Simple Moving Average (SMA) of typical prices
		sum := decimal.Zero
		for _, price := range window {
			sum = sum.Add(price)
		}
		sma := sum.Div(decimal.NewFromInt(int64(i.params.Period)))

		// Calculate Mean Deviation
		meanDeviation := decimal.Zero
		for _, price := range window {
			deviation := price.Sub(sma).Abs()
			meanDeviation = meanDeviation.Add(deviation)
		}
		meanDeviation = meanDeviation.Div(decimal.NewFromInt(int64(i.params.Period)))

		// Calculate CCI
		// CCI = (TP - SMA) / (0.015 * Mean Deviation)
		if meanDeviation.Equal(decimal.Zero) {
			cci[j] = decimal.Zero
		} else {
			// 0.015 is the constant factor used in CCI calculation
			constant := decimal.NewFromFloat(0.015)
			denominator := constant.Mul(meanDeviation)
			cci[j] = values[j+i.params.Period-1].Sub(sma).Div(denominator)
		}
	}

	return cci, nil
}
