package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type Ichimoku struct {
	BaseIndicator[IchimokuParams]
}

type IchimokuParams struct {
	TenkanPeriod int       `json:"tenkan_period" validate:"gte=2,lte=50" min:"2" max:"50" step:"1" default:"9"`
	KijunPeriod  int       `json:"kijun_period" validate:"gte=2,lte=100" min:"2" max:"100" step:"1" default:"26"`
	SenkouSpanB  int       `json:"senkou_span_b" validate:"gte=2,lte=100" min:"2" max:"100" step:"1" default:"52"`
	Displacement int       `json:"displacement" validate:"gte=1,lte=50" min:"1" max:"50" step:"1" default:"26"`
	Field        FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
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
		BaseIndicator: BaseIndicator[IchimokuParams]{
			Id:          "ichimoku",
			Name:        "Ichimoku Cloud",
			Acronym:     "Ichimoku",
			Description: "The Ichimoku Cloud is a comprehensive indicator that shows support/resistance, momentum, and trend direction using multiple time-based calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "support", "resistance", "momentum", "cloud"},
		},
	}
}

func (i *Ichimoku) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  IchimokuParams{},
	}
}

func (i *Ichimoku) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[IchimokuParams](s)
}

// Run calculates the Ichimoku Cloud for a given set of candlesticks
func (i *Ichimoku) Run(parameters any, candlesticks []hermesModels.CandleStick) (*IchimokuOutput, error) {
	params, err := ValidateIndicatorParams[IchimokuParams](parameters)
	if err != nil {
		return nil, err
	}

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	maxPeriod := max(params.TenkanPeriod, params.KijunPeriod, params.SenkouSpanB)
	minRequired := maxPeriod + params.Displacement

	if n < minRequired {
		return nil, pkg.ErrInsufficientCandles
	}

	// Calculate Tenkan-sen (Conversion Line)
	tenkanSen := i.calculateMidpoint(values, params.TenkanPeriod)

	// Calculate Kijun-sen (Base Line)
	kijunSen := i.calculateMidpoint(values, params.KijunPeriod)

	// Calculate Senkou Span A (Leading Span A)
	senkouSpanA := i.calculateSenkouSpanA(tenkanSen, kijunSen)

	// Calculate Senkou Span B (Leading Span B)
	senkouSpanB := i.calculateMidpoint(values, params.SenkouSpanB)

	// Calculate Chikou Span (Lagging Span)
	chikouSpan := i.calculateChikouSpan(values, params.Displacement)

	return &IchimokuOutput{
		TenkanSen:   tenkanSen,
		KijunSen:    kijunSen,
		SenkouSpanA: senkouSpanA,
		SenkouSpanB: senkouSpanB,
		ChikouSpan:  chikouSpan,
	}, nil
}

// CalculateMidpoint calculates the midpoint between the highest high and lowest low
func (i *Ichimoku) calculateMidpoint(values []float64, period int) []float64 {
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

// CalculateSenkouSpanA calculates Senkou Span A
func (i *Ichimoku) calculateSenkouSpanA(tenkanSen, kijunSen []float64) []float64 {
	// Senkou Span A = (Tenkan-sen + Kijun-sen) / 2
	// Need to align the arrays properly
	minLen := min(len(tenkanSen), len(kijunSen))
	result := make([]float64, minLen)

	for j := 0; j < minLen; j++ {
		result[j] = (tenkanSen[j] + kijunSen[j]) / 2
	}

	return result
}

// CalculateChikouSpan calculates Chikou Span
func (i *Ichimoku) calculateChikouSpan(values []float64, displacement int) []float64 {
	// Chikou Span = current price shifted back by displacement periods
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

// Helper functions
func max(a, b, c int) int {
	if a > b {
		if a > c {
			return a
		}
		return c
	}
	if b > c {
		return b
	}
	return c
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
