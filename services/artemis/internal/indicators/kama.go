package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Kaufman Adaptive Moving Average (KAMA)
// ===========================================================================

type KAMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

type KAMA struct {
	models.Indicator
	params KAMAParams
}

func NewKAMA(params KAMAParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	kama := &KAMA{
		Indicator: models.Indicator{
			Name:        "Kaufman Adaptive Moving Average",
			Acronym:     "KAMA",
			Description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market conditions by adjusting its smoothing factor based on market efficiency.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
		},
		params: params,
	}

	return kama, nil
}

func (i *KAMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "kama",
		Name:        "Kaufman Adaptive Moving Average",
		Acronym:     "KAMA",
		Description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market conditions by adjusting its smoothing factor based on market efficiency.",
		Category:    "trend",
		Tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
		Parameters:  KAMAParams{},
	}
}

func (i *KAMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	kama := make([]decimal.Decimal, n-period+1)

	// Initialize first KAMA value as SMA
	sum := decimal.Zero
	for j := 0; j < period; j++ {
		sum = sum.Add(values[j])
	}
	kama[0] = sum.Div(decimal.NewFromInt(int64(period)))

	// Calculate KAMA for subsequent values
	for j := period; j < n; j++ {
		idx := j - period + 1

		// Calculate efficiency ratio
		change := values[j].Sub(values[j-period])
		volatility := decimal.Zero
		for k := 0; k < period; k++ {
			volatility = volatility.Add(values[j-k].Sub(values[j-k-1]).Abs())
		}

		var efficiencyRatio decimal.Decimal
		if volatility.Equal(decimal.Zero) {
			efficiencyRatio = decimal.Zero
		} else {
			efficiencyRatio = change.Abs().Div(volatility)
		}

		// Calculate smoothing constant
		fastSC := decimal.NewFromFloat(2.0 / (2.0 + 1.0))  // 2/(2+1) = 0.6667
		slowSC := decimal.NewFromFloat(2.0 / (30.0 + 1.0)) // 2/(30+1) = 0.0645
		smoothingConstant := efficiencyRatio.Mul(fastSC.Sub(slowSC)).Add(slowSC)

		// Calculate KAMA
		kama[idx] = kama[idx-1].Add(smoothingConstant.Mul(values[j].Sub(kama[idx-1])))
	}

	return kama, nil
}
