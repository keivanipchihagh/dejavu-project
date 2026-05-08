package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Stochastic struct {
	Base models.Indicator
}

type StochasticParameters struct {
	KPeriod int `json:"k_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	DPeriod int `json:"d_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"3"`
}

type StochasticOutput struct {
	K []float64 `json:"k"`
	D []float64 `json:"d"`
}

func NewStochastic() *Stochastic {
	return &Stochastic{
		Base: models.Indicator{
			Id:          "stochastic",
			Name:        "Stochastic Oscillator",
			Acronym:     "STOCH",
			Description: `**Stochastic Oscillator** compares the latest close to the highest high and lowest low over a lookback window, scaling the result to **0–100**. The raw line is **%K**; **%D** is a moving average of %K (the signal line), which smooths noise and highlights turns.

It measures where the close sits within the recent range — high %K means the market closed near the top (strong buying), low %K means near the bottom:

- **Overbought/oversold zones** are commonly set at 80/20
- **%K crossing %D** generates trade signals
- **Divergences with price** can indicate turning points
- In strong trends, signals against the trend may fail more often

**References**

- [Stochastic Oscillator – Investopedia](https://www.investopedia.com/terms/s/stochasticoscillator.asp)
- [Stochastic Oscillator – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:stochastic_oscillator_fast_slow_and_full)`,
			Category:    "Momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
			Parameters:  models.ExtractParameterSchema[StochasticParameters](),
		},
	}
}

// Run calculates the Stochastic Oscillator.
// %K = (Close - Lowest Low) / (Highest High - Lowest Low) * 100.
// %D = SMA of %K over dPeriod.
// Indices 0..kPeriod-2 of K are 0. Indices 0..kPeriod+dPeriod-3 of D are 0.
func (s *Stochastic) Run(parameters StochasticParameters, candlesticks []models.CandleStick) (*StochasticOutput, error) {
	n := len(candlesticks)
	if n < parameters.KPeriod {
		return nil, pkg.ErrInsufficientCandles
	}

	highs, err := utils.ExtractFieldValues(candlesticks, utils.FieldHigh)
	if err != nil {
		return nil, err
	}
	lows, err := utils.ExtractFieldValues(candlesticks, utils.FieldLow)
	if err != nil {
		return nil, err
	}
	closes, err := utils.ExtractFieldValues(candlesticks, utils.FieldClose)
	if err != nil {
		return nil, err
	}

	k := make([]float64, n)
	d := make([]float64, n)

	for j := parameters.KPeriod - 1; j < n; j++ {
		highestHigh := highs[j]
		lowestLow := lows[j]
		for i := j - parameters.KPeriod + 1; i < j; i++ {
			if highs[i] > highestHigh {
				highestHigh = highs[i]
			}
			if lows[i] < lowestLow {
				lowestLow = lows[i]
			}
		}
		diff := highestHigh - lowestLow
		if diff == 0 {
			k[j] = 100
		} else {
			k[j] = (closes[j] - lowestLow) / diff * 100
		}
	}

	// %D = SMA of %K
	dStart := parameters.KPeriod - 1 + parameters.DPeriod - 1
	for j := dStart; j < n; j++ {
		d[j] = utils.Average(k[j-parameters.DPeriod+1 : j+1])
	}

	return &StochasticOutput{K: k, D: d}, nil
}
