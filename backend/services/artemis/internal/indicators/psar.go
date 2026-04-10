package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
)

type Psar struct {
	Base models.Indicator
}

type PsarParameters struct {
	AfStart     float64 `json:"af_start" validate:"gt=0,lte=1" min:"0.01" max:"1" step:"0.01" default:"0.02"`
	AfIncrement float64 `json:"af_increment" validate:"gt=0,lte=1" min:"0.01" max:"1" step:"0.01" default:"0.02"`
	AfMax       float64 `json:"af_max" validate:"gt=0,lte=1" min:"0.01" max:"1" step:"0.01" default:"0.2"`
}

type PsarOutput struct {
	Sar       []float64 `json:"sar"`
	Direction []float64 `json:"direction"` // 1 = bullish (SAR below price), -1 = bearish (SAR above price)
}

func NewPsar() *Psar {
	return &Psar{
		Base: models.Indicator{
			Id:      "psar",
			Name:    "Parabolic SAR",
			Acronym: "PSAR",
			Description: `**Parabolic SAR (Stop and Reverse)** plots a trailing dot that follows price: **below** in an uptrend, **above** in a downtrend. When price crosses the dot, the trend flips and the dot resets to the opposite side.

The dot accelerates toward price using an **acceleration factor (AF)** that starts small and increases each time a new extreme is made, up to a cap.

Common usage:

- **Trend direction** — dot below price = bullish, dot above = bearish
- **Trailing stop** — the dot acts as a dynamic stop-loss level
- **Entry signals** — trend flips (dot switches side) are entry triggers
- Works best in **trending markets**; whipsaws in sideways conditions

**References**

- [Parabolic SAR – Investopedia](https://www.investopedia.com/terms/p/parabolicindicator.asp)
- [Parabolic SAR – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:parabolic_sar)`,
			Category:   "Trend",
			Tags:       []string{"trend", "stop-loss", "trailing"},
			Parameters: models.ExtractParameterSchema[PsarParameters](),
		},
	}
}

// initPsarState determines the initial trend direction from the first two bars
// and returns the initial SAR, extreme point, direction, and acceleration factor.
func initPsarState(candlesticks []models.CandleStick, afStart float64) (sar, ep, af float64, isLong bool) {
	if candlesticks[1].Close >= candlesticks[0].Close {
		// Start bullish
		isLong = true
		sar = candlesticks[0].Low
		ep = candlesticks[1].High
	} else {
		// Start bearish
		isLong = false
		sar = candlesticks[0].High
		ep = candlesticks[1].Low
	}
	af = afStart
	return sar, ep, af, isLong
}

// updateEpAndAf updates the extreme point and acceleration factor when a new extreme is reached.
// Returns the updated ep, af values.
func updateEpAndAf(ep, af, newExtreme, afIncrement, afMax float64) (float64, float64) {
	if newExtreme != ep {
		ep = newExtreme
		af = math.Min(af+afIncrement, afMax)
	}
	return ep, af
}

// clampSar ensures SAR doesn't penetrate recent bars.
// For bullish: SAR must be at or below the low of the prior two bars.
// For bearish: SAR must be at or above the high of the prior two bars.
func clampSar(sar float64, isLong bool, candlesticks []models.CandleStick, idx int) float64 {
	if isLong {
		prev1Low := candlesticks[idx-1].Low
		prev2Low := candlesticks[idx-2].Low
		sar = math.Min(sar, math.Min(prev1Low, prev2Low))
	} else {
		prev1High := candlesticks[idx-1].High
		prev2High := candlesticks[idx-2].High
		sar = math.Max(sar, math.Max(prev1High, prev2High))
	}
	return sar
}

// checkReversal checks if SAR has been penetrated and a reversal should occur.
// Returns whether a reversal happened and the new SAR value after reversal.
func checkReversal(sar float64, isLong bool, candle models.CandleStick, ep float64) (bool, float64) {
	if isLong && candle.Low < sar {
		return true, ep
	}
	if !isLong && candle.High > sar {
		return true, ep
	}
	return false, sar
}

// Run calculates the Parabolic SAR indicator.
// Requires at least 3 candlesticks.
// Index 0 has no meaningful SAR; computation starts from index 1.
func (p *Psar) Run(parameters PsarParameters, candlesticks []models.CandleStick) (*PsarOutput, error) {
	n := len(candlesticks)
	if n < 3 {
		return nil, pkg.ErrInsufficientCandles
	}

	sarArr := make([]float64, n)
	dirArr := make([]float64, n)

	sar, ep, af, isLong := initPsarState(candlesticks, parameters.AfStart)

	// Set initial values at index 1
	sarArr[1] = sar
	if isLong {
		dirArr[1] = 1
	} else {
		dirArr[1] = -1
	}

	for i := 2; i < n; i++ {
		candle := candlesticks[i]

		// Calculate next SAR
		nextSar := sar + af*(ep-sar)

		// Clamp SAR against prior bars
		nextSar = clampSar(nextSar, isLong, candlesticks, i)

		// Check for reversal
		reversed, reversedSar := checkReversal(nextSar, isLong, candle, ep)
		if reversed {
			isLong = !isLong
			sar = reversedSar
			af = parameters.AfStart
			if isLong {
				ep = candle.High
			} else {
				ep = candle.Low
			}
		} else {
			sar = nextSar
			// Update EP and AF
			if isLong {
				if candle.High > ep {
					ep, af = updateEpAndAf(ep, af, candle.High, parameters.AfIncrement, parameters.AfMax)
				}
			} else {
				if candle.Low < ep {
					ep, af = updateEpAndAf(ep, af, candle.Low, parameters.AfIncrement, parameters.AfMax)
				}
			}
		}

		sarArr[i] = sar
		if isLong {
			dirArr[i] = 1
		} else {
			dirArr[i] = -1
		}
	}

	return &PsarOutput{Sar: sarArr, Direction: dirArr}, nil
}
