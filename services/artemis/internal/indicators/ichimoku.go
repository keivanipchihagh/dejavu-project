package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

type Ichimoku struct{}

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
	return &Ichimoku{}
}

func (i *Ichimoku) ParseParameters(s *structpb.Struct) (any, error) {
	return utils.ParseParameters[IchimokuParameters](s)
}

// Run calculates the Ichimoku values for the given parameters and candlesticks.
func (i *Ichimoku) Run(parameters any, candlesticks []models.CandleStick) (map[string][]float64, error) {
	parsedParameters, err := utils.ValidateParameters[IchimokuParameters](parameters)
	if err != nil {
		return nil, err
	}
	out, err := i.RunTyped(parsedParameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return utils.StructToMapSlices(out), nil
}

// RunTyped calculates the Ichimoku values for the given parameters and candlesticks.
func (i *Ichimoku) RunTyped(parameters IchimokuParameters, candlesticks []models.CandleStick) (*IchimokuOutput, error) {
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
