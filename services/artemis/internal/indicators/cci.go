package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type CCI struct {
	BaseIndicator[CCIParams]
}

type CCIParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewCCI() *CCI {
	return &CCI{
		BaseIndicator: BaseIndicator[CCIParams]{
			Id:          "cci",
			Name:        "Commodity Channel Index",
			Acronym:     "CCI",
			Description: "The Commodity Channel Index (CCI) measures the current price level relative to an average price level over a given time period, identifying cyclical trends and overbought/oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold", "cyclical"},
		},
	}
}

func (i *CCI) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  CCIParams{},
	}
}

func (i *CCI) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[CCIParams](s)
}

// Run calculates the Commodity Channel Index (CCI) for a given set of values
func (i *CCI) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(CCIParams)
	n := len(values)
	if n < params.Period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	cci := make([]decimal.Decimal, n-params.Period+1)

	// Calculate CCI for each period
	for j := 0; j <= n-params.Period; j++ {
		// Calculate typical price (TP) for the current window
		// For simplicity, we'll use the price values directly as typical prices
		// In a real implementation, you might want to use (High + Low + Close) / 3
		window := values[j : j+params.Period]

		// Calculate Simple Moving Average (SMA) of typical prices
		sum := decimal.Zero
		for _, price := range window {
			sum = sum.Add(price)
		}
		sma := sum.Div(decimal.NewFromInt(int64(params.Period)))

		// Calculate Mean Deviation
		meanDeviation := decimal.Zero
		for _, price := range window {
			deviation := price.Sub(sma).Abs()
			meanDeviation = meanDeviation.Add(deviation)
		}
		meanDeviation = meanDeviation.Div(decimal.NewFromInt(int64(params.Period)))

		// Calculate CCI
		// CCI = (TP - SMA) / (0.015 * Mean Deviation)
		if meanDeviation.Equal(decimal.Zero) {
			cci[j] = decimal.Zero
		} else {
			// 0.015 is the constant factor used in CCI calculation
			constant := decimal.NewFromFloat(0.015)
			denominator := constant.Mul(meanDeviation)
			cci[j] = values[j+params.Period-1].Sub(sma).Div(denominator)
		}
	}

	return cci, nil
}
