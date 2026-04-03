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
			Id:          "sma",
			Name:        "Simple Moving Average",
			Acronym:     "SMA",
			Description: "Calculates the arithmetic mean of a given set of prices over a specific number of periods.",
			Category:    "Trend",
			Tags:        []string{"trend", "moving-average", "smoothing"},
			Parameters:  models.ExtractParameterSchema[SmaParameters](),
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
			Id:          "ema",
			Name:        "Exponential Moving Average",
			Acronym:     "EMA",
			Description: "A weighted moving average that gives more significance to recent prices.",
			Category:    "Trend",
			Tags:        []string{"trend", "moving-average", "smoothing"},
			Parameters:  models.ExtractParameterSchema[EmaParameters](),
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
			Id:          "smma",
			Name:        "Smoothed Moving Average",
			Acronym:     "SMMA",
			Description: "A smoothed moving average that applies equal weight to all prices in the calculation.",
			Category:    "Trend",
			Tags:        []string{"trend", "moving-average", "smoothing"},
			Parameters:  models.ExtractParameterSchema[SmmaParameters](),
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
			Id:          "wma",
			Name:        "Weighted Moving Average",
			Acronym:     "WMA",
			Description: "A moving average that assigns linearly increasing weights to more recent prices.",
			Category:    "Trend",
			Tags:        []string{"trend", "moving-average", "smoothing"},
			Parameters:  models.ExtractParameterSchema[WmaParameters](),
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
