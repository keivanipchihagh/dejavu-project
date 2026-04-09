package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Macd struct {
	Base models.Indicator
}

type MacdParameters struct {
	FastPeriod   int             `json:"fast_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"12"`
	SlowPeriod   int             `json:"slow_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"26"`
	SignalPeriod int             `json:"signal_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"9"`
	Field        utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type MacdOutput struct {
	Macd      []float64 `json:"macd"`
	Signal    []float64 `json:"signal"`
	Histogram []float64 `json:"histogram"`
}

func NewMacd() *Macd {
	return &Macd{
		Base: models.Indicator{
			Id:          "macd",
			Name:        "Moving Average Convergence Divergence",
			Acronym:     "MACD",
			Description: `**MACD (Moving Average Convergence Divergence)** is built from two EMAs of the same price series: a **faster EMA** minus a **slower EMA** forms the MACD line, tracking how short-term momentum differs from longer-term momentum. A third EMA of the MACD line — the **signal line** — smooths those swings. The **histogram** is MACD minus signal, highlighting acceleration and deceleration.

MACD measures convergence and divergence of moving averages. Common signals:

- **Signal-line crossovers** — MACD crossing above/below the signal line
- **Zero-line crosses** — MACD moving above/below zero indicates trend shift
- **Histogram expansion/contraction** — shows momentum acceleration
- **Divergence versus price** — can signal trend exhaustion

**References**

- [MACD – Investopedia](https://www.investopedia.com/terms/m/macd.asp)
- [MACD – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:moving_average_convergence_divergence_macd)`,
			Category:    "Trend",
			Tags:        []string{"trend", "momentum", "moving-average"},
			Parameters:  models.ExtractParameterSchema[MacdParameters](),
		},
	}
}

// Run calculates the MACD indicator.
// MACD line = EMA(fast) - EMA(slow).
// Signal line = EMA of the MACD line over the signal period.
// Histogram = MACD - Signal.
// Requires at least slow_period candles. Signal starts at index slow_period - 1 + signal_period - 1.
func (m *Macd) Run(parameters MacdParameters, candlesticks []models.CandleStick) (*MacdOutput, error) {
	n := len(candlesticks)

	if parameters.FastPeriod >= parameters.SlowPeriod {
		return nil, pkg.ErrInvalidParameters
	}
	if n < parameters.SlowPeriod {
		return nil, pkg.ErrInsufficientCandles
	}

	// Calculate fast and slow EMAs
	fastEma := NewEma()
	fastOut, _ := fastEma.Run(EmaParameters{Period: parameters.FastPeriod, Field: parameters.Field}, candlesticks)
	slowEma := NewEma()
	slowOut, _ := slowEma.Run(EmaParameters{Period: parameters.SlowPeriod, Field: parameters.Field}, candlesticks)

	// MACD line: only valid from index slowPeriod-1 onward (where both EMAs are valid)
	macdLine := make([]float64, n)
	for j := parameters.SlowPeriod - 1; j < n; j++ {
		macdLine[j] = fastOut.Ema[j] - slowOut.Ema[j]
	}

	// Signal line: EMA of the MACD values starting from slowPeriod-1
	signal := make([]float64, n)
	histogram := make([]float64, n)

	signalStart := parameters.SlowPeriod - 1 + parameters.SignalPeriod - 1
	if signalStart < n {
		// Seed the signal EMA with the average of the first signalPeriod MACD values
		sum := 0.0
		for j := parameters.SlowPeriod - 1; j < parameters.SlowPeriod-1+parameters.SignalPeriod; j++ {
			sum += macdLine[j]
		}
		signal[signalStart] = sum / float64(parameters.SignalPeriod)
		histogram[signalStart] = macdLine[signalStart] - signal[signalStart]

		multiplier := 2.0 / float64(parameters.SignalPeriod+1)
		for j := signalStart + 1; j < n; j++ {
			signal[j] = (macdLine[j]-signal[j-1])*multiplier + signal[j-1]
			histogram[j] = macdLine[j] - signal[j]
		}
	}

	return &MacdOutput{Macd: macdLine, Signal: signal, Histogram: histogram}, nil
}
