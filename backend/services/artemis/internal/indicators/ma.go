package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

// ---- SMA ----

type Sma struct {
	Base models.Indicator
}

type SmaParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type SmaOutput struct {
	Sma []float64 `json:"sma"`
}

func NewSma() *Sma {
	return &Sma{
		Base: models.Indicator{
			Id:      "sma",
			Name:    "Simple Moving Average",
			Acronym: "SMA",
			Description: `The simple moving average sums the last N prices and divides by N, giving each bar in the window equal weight. Each new bar drops the oldest observation and adds the newest, so the line tracks the rolling average level of the chosen field.

It measures the consensus price over the window: price above the SMA often reads as short-term strength relative to that average; below, weakness. SMAs are smooth but lag turns because every point in the window counts equally; crossovers between two SMAs of different lengths are a classic trend-following construct.`,
			Category:   "Trend",
			Tags:       []string{"trend", "moving-average", "smoothing"},
			Parameters: models.ExtractParameterSchema[SmaParameters](),
		},
	}
}

// Run calculates the Simple Moving Average.
// Output is aligned with input: indices 0..period-2 are 0, then sma[i] = avg(values[i-period+1 : i+1]).
func (s *Sma) Run(parameters SmaParameters, candlesticks []models.CandleStick) (*SmaOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	sma := make([]float64, n)
	for j := parameters.Period - 1; j < n; j++ {
		sma[j] = utils.Average(values[j-parameters.Period+1 : j+1])
	}
	return &SmaOutput{Sma: sma}, nil
}

// ---- EMA ----

type Ema struct {
	Base models.Indicator
}

type EmaParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type EmaOutput struct {
	Ema []float64 `json:"ema"`
}

func NewEma() *Ema {
	return &Ema{
		Base: models.Indicator{
			Id:      "ema",
			Name:    "Exponential Moving Average",
			Acronym: "EMA",
			Description: `An exponential moving average applies a constant smoothing factor (here, tied to the period) so the newest price influences the result more than older prices, while still retaining memory of the full series. It updates recursively from a seeded average over the first N bars, reacting faster than an SMA of the same length.

It measures the recent equilibrium price with less lag than an SMA, so turns appear sooner but the line is also more sensitive to noise. Traders use EMA slope and crossovers (e.g., fast vs. slow EMA) to infer trend and use EMAs as dynamic support or resistance, especially on higher timeframes.`,
			Category:   "Trend",
			Tags:       []string{"trend", "moving-average", "smoothing"},
			Parameters: models.ExtractParameterSchema[EmaParameters](),
		},
	}
}

// Run calculates the Exponential Moving Average.
// Seeded with the SMA of the first period values. Multiplier = 2 / (period + 1).
// Indices 0..period-2 are 0.
func (e *Ema) Run(parameters EmaParameters, candlesticks []models.CandleStick) (*EmaOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	ema := make([]float64, n)
	multiplier := 2.0 / float64(parameters.Period+1)

	ema[parameters.Period-1] = utils.Average(values[:parameters.Period])
	for j := parameters.Period; j < n; j++ {
		ema[j] = (values[j]-ema[j-1])*multiplier + ema[j-1]
	}
	return &EmaOutput{Ema: ema}, nil
}

// ---- SMMA (Smoothed Moving Average) ----

type Smma struct {
	Base models.Indicator
}

type SmmaParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type SmmaOutput struct {
	Smma []float64 `json:"smma"`
}

func NewSmma() *Smma {
	return &Smma{
		Base: models.Indicator{
			Id:      "smma",
			Name:    "Smoothed Moving Average",
			Acronym: "SMMA",
			Description: `The smoothed moving average (SMMA), related to Wilder's RMA, updates by blending the prior SMMA with the new price using a fixed recurrence—effectively a long memory smoother with slower decay than an EMA of comparable period. It is seeded from the simple average of the first window, then each step pulls the line toward new data gradually.

It measures a very stable central tendency, emphasizing persistence over responsiveness. That makes it useful when you want less whipsaw than an EMA and a line that represents a slow-moving fair value; RSI and ATR-style smoothing often use the same family of update rules.`,
			Category:   "Trend",
			Tags:       []string{"trend", "moving-average", "smoothing"},
			Parameters: models.ExtractParameterSchema[SmmaParameters](),
		},
	}
}

// Run calculates the Smoothed Moving Average (also known as RMA).
// Seeded with the SMA of the first period values. Multiplier = 1 / period.
// Indices 0..period-2 are 0.
func (s *Smma) Run(parameters SmmaParameters, candlesticks []models.CandleStick) (*SmmaOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	smma := make([]float64, n)
	period := float64(parameters.Period)

	smma[parameters.Period-1] = utils.Average(values[:parameters.Period])
	for j := parameters.Period; j < n; j++ {
		smma[j] = (smma[j-1]*(period-1) + values[j]) / period
	}
	return &SmmaOutput{Smma: smma}, nil
}

// ---- WMA (Weighted Moving Average) ----

type Wma struct {
	Base models.Indicator
}

type WmaParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type WmaOutput struct {
	Wma []float64 `json:"wma"`
}

func NewWma() *Wma {
	return &Wma{
		Base: models.Indicator{
			Id:      "wma",
			Name:    "Weighted Moving Average",
			Acronym: "WMA",
			Description: `The weighted moving average multiplies each price in the window by a linear weight (oldest gets weight 1, newest gets weight N) and divides by the sum of weights. Recent closes dominate the value, but older bars still contribute in a fixed proportion unlike the exponential decay of an EMA.

It measures directional bias with stronger emphasis on the latest action than an SMA, while remaining deterministic and easy to reason about window-by-window. Steep WMA versus flat price can highlight urgency in the recent leg; comparing WMA to SMA or EMA of the same period shows whether short-term flow is ahead of or behind the broader average.`,
			Category:   "Trend",
			Tags:       []string{"trend", "moving-average", "smoothing"},
			Parameters: models.ExtractParameterSchema[WmaParameters](),
		},
	}
}

// Run calculates the Weighted Moving Average.
// Weights are linear: oldest price gets weight 1, newest gets weight period.
// Indices 0..period-2 are 0.
func (w *Wma) Run(parameters WmaParameters, candlesticks []models.CandleStick) (*WmaOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	wma := make([]float64, n)
	denominator := float64(parameters.Period * (parameters.Period + 1) / 2)

	for j := parameters.Period - 1; j < n; j++ {
		weightedSum := 0.0
		for k := 0; k < parameters.Period; k++ {
			weight := float64(k + 1)
			weightedSum += values[j-parameters.Period+1+k] * weight
		}
		wma[j] = weightedSum / denominator
	}
	return &WmaOutput{Wma: wma}, nil
}
