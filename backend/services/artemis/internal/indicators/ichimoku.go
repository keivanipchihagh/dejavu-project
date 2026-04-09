package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Ichimoku struct {
	Base models.Indicator
}

type IchimokuParameters struct {
	TenkanPeriod int             `json:"tenkan_period" validate:"gte=2,lte=50" min:"2" max:"50" step:"1" default:"9"`
	KijunPeriod  int             `json:"kijun_period" validate:"gte=2,lte=100" min:"2" max:"100" step:"1" default:"26"`
	SenkouSpanB  int             `json:"senkou_span_b" validate:"gte=2,lte=100" min:"2" max:"100" step:"1" default:"52"`
	Displacement int             `json:"displacement" validate:"gte=1,lte=50" min:"1" max:"50" step:"1" default:"26"`
	Field        utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type IchimokuOutput struct {
	TenkanSen   []float64 `json:"tenkan_sen"`
	KijunSen    []float64 `json:"kijun_sen"`
	SenkouSpanA []float64 `json:"senkou_span_a"`
	SenkouSpanB []float64 `json:"senkou_span_b"`
	ChikouSpan  []float64 `json:"chikou_span"`
}

func NewIchimoku() *Ichimoku {
	return &Ichimoku{
		Base: models.Indicator{
			Id:      "ichimoku",
			Name:    "Ichimoku Cloud",
			Acronym: "ICHI",
			Description: `Ichimoku combines several lines derived from midpoints of highs and lows over different periods: Tenkan-sen (conversion) reacts faster; Kijun-sen (base) is slower. Senkou Span A and B form the "cloud" ahead of price when plotted with displacement; their thickness and order color the future bias. Chikou span is the current price shifted backward so you compare today's action to past levels.

It measures trend, equilibrium, and likely support/resistance in one view: price above a thick bullish cloud often supports uptrend narratives; below a bearish cloud, the opposite. Crosses of Tenkan and Kijun, price relative to the cloud, and Chikou versus historical price are common interpretation anchors. This implementation computes mid-range lines from the selected price field for each component.`,
			Category:   "Trend",
			Tags:       []string{"trend", "support", "resistance", "cloud"},
			Parameters: models.ExtractParameterSchema[IchimokuParameters](),
		},
	}
}

// RunTyped calculates the Ichimoku indicator.
func (i *Ichimoku) Run(parameters IchimokuParameters, candlesticks []models.CandleStick) (*IchimokuOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	maxPeriod := max(parameters.TenkanPeriod, parameters.KijunPeriod, parameters.SenkouSpanB)
	minRequired := maxPeriod + parameters.Displacement

	if n < minRequired {
		return nil, pkg.ErrInsufficientCandles
	}

	tenkanSen := calculateMidpoint(values, parameters.TenkanPeriod)
	kijunSen := calculateMidpoint(values, parameters.KijunPeriod)
	senkouSpanA := calculateSenkouSpanA(tenkanSen, kijunSen)
	senkouSpanB := calculateMidpoint(values, parameters.SenkouSpanB)
	chikouSpan := calculateChikouSpan(values, parameters.Displacement)

	return &IchimokuOutput{
		TenkanSen:   tenkanSen,
		KijunSen:    kijunSen,
		SenkouSpanA: senkouSpanA,
		SenkouSpanB: senkouSpanB,
		ChikouSpan:  chikouSpan,
	}, nil
}

// calculateMidpoint calculates the midpoint between the highest high and lowest low
// Midpoint = (Highest High + Lowest Low) / 2
func calculateMidpoint(values []float64, period int) []float64 {
	n := len(values)
	result := make([]float64, n-period+1)

	for j := 0; j <= n-period; j++ {
		high := values[j]
		low := values[j]

		// Find highest high and lowest low in the period
		for k := 1; k < period; k++ {
			if values[j+k] > high {
				high = values[j+k]
			}
			if values[j+k] < low {
				low = values[j+k]
			}
		}

		// Calculate midpoint
		result[j] = (high + low) / 2
	}

	return result
}

// calculateSenkouSpanA calculates Senkou Span A
// Senkou Span A = (Tenkan-sen + Kijun-sen) / 2
func calculateSenkouSpanA(tenkanSen, kijunSen []float64) []float64 {
	minLen := min(len(tenkanSen), len(kijunSen))
	result := make([]float64, minLen)

	for j := range minLen {
		result[j] = (tenkanSen[j] + kijunSen[j]) / 2
	}

	return result
}

// calculateChikouSpan calculates Chikou Span
// Chikou Span = current price shifted back by displacement periods
func calculateChikouSpan(values []float64, displacement int) []float64 {
	n := len(values)
	if n < displacement {
		return []float64{}
	}

	result := make([]float64, n-displacement)
	for j := 0; j < n-displacement; j++ {
		result[j] = values[j+displacement]
	}
	return result
}
