package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
)

type Atr struct {
	Base models.Indicator
}

type AtrParameters struct {
	Period int `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
}

type AtrOutput struct {
	Atr []float64 `json:"atr"`
}

func NewAtr() *Atr {
	return &Atr{
		Base: models.Indicator{
			Id:      "atr",
			Name:    "Average True Range",
			Acronym: "ATR",
			Description: `**Average True Range (ATR)** starts from the **true range** of each bar: the greatest of the current high–low range, the distance from the prior close to the current high, and the distance from the prior close to the current low. Those true ranges are smoothed with a **Wilder-style average**.

ATR measures how far price typically moves per bar in absolute terms, not direction:

- Larger ATR implies wider stops or position sizing adjustments
- Comparing ATR across time shows whether **volatility is rising or falling**
- It is not a timing signal — it is a **scale for risk** and range expectations

**References**

- [ATR – Investopedia](https://www.investopedia.com/terms/a/atr.asp)
- [ATR – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:average_true_range_atr)`,
			Category:   "Volatility",
			Tags:       []string{"volatility", "range", "true-range"},
			Parameters: models.ExtractParameterSchema[AtrParameters](),
		},
	}
}

// Run calculates the Average True Range.
// TR = max(high-low, |high-prevClose|, |low-prevClose|).
// ATR is seeded with the average of the first period TRs, then smoothed using SMMA formula.
// Indices 0..period-1 are 0.
func (a *Atr) Run(parameters AtrParameters, candlesticks []models.CandleStick) (*AtrOutput, error) {
	n := len(candlesticks)
	if n < parameters.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	// Calculate true ranges (TR[0] is undefined, start from index 1)
	tr := make([]float64, n)
	for j := 1; j < n; j++ {
		high := candlesticks[j].High
		low := candlesticks[j].Low
		prevClose := candlesticks[j-1].Close
		tr[j] = math.Max(high-low, math.Max(math.Abs(high-prevClose), math.Abs(low-prevClose)))
	}

	atr := make([]float64, n)
	// Seed: average of first period TRs (indices 1..period)
	sum := 0.0
	for j := 1; j <= parameters.Period; j++ {
		sum += tr[j]
	}
	atr[parameters.Period] = sum / float64(parameters.Period)

	// SMMA smoothing
	period := float64(parameters.Period)
	for j := parameters.Period + 1; j < n; j++ {
		atr[j] = (atr[j-1]*(period-1) + tr[j]) / period
	}

	return &AtrOutput{Atr: atr}, nil
}
