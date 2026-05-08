package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Bbands struct {
	Base models.Indicator
}

type BbandsParameters struct {
	Period    int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	StdDevMul float64         `json:"std_dev_mul" validate:"gte=0.1,lte=5" min:"0.1" max:"5" step:"0.1" default:"2"`
	Field     utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type BbandsOutput struct {
	Upper  []float64 `json:"upper"`
	Middle []float64 `json:"middle"`
	Lower  []float64 `json:"lower"`
}

func NewBbands() *Bbands {
	return &Bbands{
		Base: models.Indicator{
			Id:      "bbands",
			Name:    "Bollinger Bands",
			Acronym: "BB",
			Description: `**Bollinger Bands** place a **simple moving average** at the center and draw upper and lower bands at a multiple of the **rolling standard deviation**. As volatility expands, the bands widen; as it contracts, they narrow — the envelope adapts to market conditions rather than using fixed offsets.

They measure relative high and low within the lookback window:

- Price near the **upper band** suggests strength or overextension
- Price near the **lower band** suggests weakness or oversold conditions
- **Squeezes** (narrow bands) flag potential breakouts
- Moves that **close outside the bands** can signal continuation or exhaustion

**References**

- [Bollinger Bands – Investopedia](https://www.investopedia.com/terms/b/bollingerbands.asp)
- [Bollinger Bands – BollingerBands.com](https://www.bollingerbands.com/bollinger-bands)`,
			Category:   "Volatility",
			Tags:       []string{"volatility", "bands", "standard-deviation"},
			Parameters: models.ExtractParameterSchema[BbandsParameters](),
		},
	}
}

// Run calculates Bollinger Bands.
// Middle = SMA(period). Upper = Middle + stdDevMul * stdDev. Lower = Middle - stdDevMul * stdDev.
// Indices 0..period-2 are 0.
func (b *Bbands) Run(parameters BbandsParameters, candlesticks []models.CandleStick) (*BbandsOutput, error) {
	values, err := utils.ExtractFieldValues(candlesticks, parameters.Field)
	if err != nil {
		return nil, err
	}
	n := len(values)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	upper := make([]float64, n)
	middle := make([]float64, n)
	lower := make([]float64, n)

	for j := parameters.Period - 1; j < n; j++ {
		window := values[j-parameters.Period+1 : j+1]
		mean := utils.Average(window)

		// Standard deviation
		sumSq := 0.0
		for _, v := range window {
			diff := v - mean
			sumSq += diff * diff
		}
		stdDev := math.Sqrt(sumSq / float64(parameters.Period))

		middle[j] = mean
		upper[j] = mean + parameters.StdDevMul*stdDev
		lower[j] = mean - parameters.StdDevMul*stdDev
	}

	return &BbandsOutput{Upper: upper, Middle: middle, Lower: lower}, nil
}
