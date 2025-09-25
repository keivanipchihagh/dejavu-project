package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// ===========================================================================
// Ichimoku Cloud
// ===========================================================================

type IchimokuParams struct {
	TenkanPeriod int `json:"tenkan_period" validate:"gt=0" min:"2" max:"50" step:"1" default:"9"`
	KijunPeriod  int `json:"kijun_period" validate:"gt=0" min:"2" max:"100" step:"1" default:"26"`
	SenkouSpanB  int `json:"senkou_span_b" validate:"gt=0" min:"2" max:"100" step:"1" default:"52"`
	Displacement int `json:"displacement" validate:"gt=0" min:"1" max:"50" step:"1" default:"26"`
}

type IchimokuResult struct {
	TenkanSen   []decimal.Decimal `json:"tenkan_sen"`
	KijunSen    []decimal.Decimal `json:"kijun_sen"`
	SenkouSpanA []decimal.Decimal `json:"senkou_span_a"`
	SenkouSpanB []decimal.Decimal `json:"senkou_span_b"`
	ChikouSpan  []decimal.Decimal `json:"chikou_span"`
}

type Ichimoku struct {
	models.Indicator
	params IchimokuParams
}

func NewIchimoku(params IchimokuParams) (Indicator, error) {
	validate := validator.New()
	if err := validate.Struct(params); err != nil {
		return nil, err
	}
	ichimoku := &Ichimoku{
		Indicator: models.Indicator{
			Name:        "Ichimoku Cloud",
			Acronym:     "Ichimoku",
			Description: "The Ichimoku Cloud is a comprehensive indicator that shows support/resistance, momentum, and trend direction using multiple time-based calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "support", "resistance", "momentum", "cloud"},
		},
		params: params,
	}

	return ichimoku, nil
}

func (i *Ichimoku) Metadata() models.Indicator {
	return models.Indicator{
		Id:          "ichimoku",
		Name:        "Ichimoku Cloud",
		Acronym:     "Ichimoku",
		Description: "The Ichimoku Cloud is a comprehensive indicator that shows support/resistance, momentum, and trend direction using multiple time-based calculations.",
		Category:    "trend",
		Tags:        []string{"trend", "support", "resistance", "momentum", "cloud"},
		Parameters:  IchimokuParams{},
	}
}

func (i *Ichimoku) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	maxPeriod := max(i.params.TenkanPeriod, i.params.KijunPeriod, i.params.SenkouSpanB)
	minRequired := maxPeriod + i.params.Displacement

	if n < minRequired {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate Tenkan-sen (Conversion Line)
	tenkanSen := i.calculateMidpoint(values, i.params.TenkanPeriod)

	// Calculate Kijun-sen (Base Line)
	kijunSen := i.calculateMidpoint(values, i.params.KijunPeriod)

	// Calculate Senkou Span A (Leading Span A)
	_ = i.calculateSenkouSpanA(tenkanSen, kijunSen)

	// Calculate Senkou Span B (Leading Span B)
	_ = i.calculateMidpoint(values, i.params.SenkouSpanB)

	// Calculate Chikou Span (Lagging Span)
	_ = i.calculateChikouSpan(values, i.params.Displacement)

	// For simplicity, return Tenkan-sen as the main indicator
	// In a real implementation, you might want to return all components
	return tenkanSen, nil
}

// CalculateMidpoint calculates the midpoint between the highest high and lowest low
func (i *Ichimoku) calculateMidpoint(values []decimal.Decimal, period int) []decimal.Decimal {
	n := len(values)
	result := make([]decimal.Decimal, n-period+1)

	for j := 0; j <= n-period; j++ {
		high := values[j]
		low := values[j]

		// Find highest high and lowest low in the period
		for k := 1; k < period; k++ {
			if values[j+k].GreaterThan(high) {
				high = values[j+k]
			}
			if values[j+k].LessThan(low) {
				low = values[j+k]
			}
		}

		// Calculate midpoint
		result[j] = high.Add(low).Div(decimal.NewFromInt(2))
	}

	return result
}

// CalculateSenkouSpanA calculates Senkou Span A
func (i *Ichimoku) calculateSenkouSpanA(tenkanSen, kijunSen []decimal.Decimal) []decimal.Decimal {
	// Senkou Span A = (Tenkan-sen + Kijun-sen) / 2
	// Need to align the arrays properly
	minLen := min(len(tenkanSen), len(kijunSen))
	result := make([]decimal.Decimal, minLen)

	for j := 0; j < minLen; j++ {
		result[j] = tenkanSen[j].Add(kijunSen[j]).Div(decimal.NewFromInt(2))
	}

	return result
}

// CalculateChikouSpan calculates Chikou Span
func (i *Ichimoku) calculateChikouSpan(values []decimal.Decimal, displacement int) []decimal.Decimal {
	// Chikou Span = current price shifted back by displacement periods
	n := len(values)
	if n < displacement {
		return []decimal.Decimal{}
	}

	result := make([]decimal.Decimal, n-displacement)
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
