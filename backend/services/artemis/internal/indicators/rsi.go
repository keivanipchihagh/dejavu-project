package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Rsi struct {
	Base models.Indicator
}

type RsiParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []float64 `json:"rsi"`
}

func NewRsi() *Rsi {
	return &Rsi{
		Base: models.Indicator{
			Id:          "rsi",
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: `**Relative Strength Index (RSI)** compares average gains to average losses over a fixed lookback using **Wilder-style smoothing**. The ratio is mapped to a **0–100 scale** — strong buying pressure pushes the line up, strong selling pressure pulls it down.

RSI measures how aggressively price has risen versus fallen recently, not trend direction by itself. Common interpretation:

- Readings above **70** are often treated as **overbought**
- Readings below **30** as **oversold**
- In strong trends, RSI can stay stretched for extended periods
- **Divergences** (price makes a new extreme while RSI does not) add context
- Crosses through the **midline (50)** suggest shifts in momentum

**References**

- [RSI – Investopedia](https://www.investopedia.com/terms/r/rsi.asp)
- [RSI – Fidelity](https://www.fidelity.com/learning-center/trading-investing/technical-analysis/technical-indicator-guide/RSI)`,
			Category:    "Momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
			Parameters:  models.ExtractParameterSchema[RsiParameters](),
		},
	}
}

// Run calculates the RSI indicator.
func (i Rsi) Run(parameters RsiParameters, candlesticks []models.CandleStick) (*RsiOutput, error) {

	values, err := utils.ExtractFieldValues(candlesticks, parameters.Field)
	if err != nil {
		return nil, err
	}
	n := len(values)
	if n < parameters.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	gains := calculateGains(values)
	losses := calculateLosses(values)

	// Initialize the RSI slice
	rsi := make([]float64, n)

	// Calculate the first RSI value
	avgGain := utils.Average(gains[:parameters.Period])
	avgLoss := utils.Average(losses[:parameters.Period])
	rsi[parameters.Period] = calculateRSI(avgGain, avgLoss)

	// Calculate the remaining RSI values
	for j := parameters.Period + 1; j < n; j++ {
		period := float64(parameters.Period)
		avgGain = (avgGain*(period-1) + gains[j-1]) / period
		avgLoss = (avgLoss*(period-1) + losses[j-1]) / period
		rsi[j] = calculateRSI(avgGain, avgLoss)
	}
	return &RsiOutput{Rsi: rsi}, nil
}

// calculateGains returns the absolute values of positive changes
func calculateGains(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] < 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] > 0.0 {
			// Convert positive changes to positive values for gain calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
}

// calculateLosses returns the absolute values of negative changes
func calculateLosses(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] > 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] < 0.0 {
			// Convert negative changes to positive values for loss calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
}

// calculateRSI calculates the RSI value from average gain and average loss.
func calculateRSI(avgGain, avgLoss float64) float64 {
	// If there are no losses, RSI should be 100
	if avgLoss == 0 {
		return 100
	}
	// If there are no gains, RSI should be 0
	if avgGain == 0 {
		return 0
	}
	rs := avgGain / avgLoss
	return 100 - (100 / (1 + rs))
}
