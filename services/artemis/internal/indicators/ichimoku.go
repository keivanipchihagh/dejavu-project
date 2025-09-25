package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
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
	TenkanSen   []decimal.Decimal `json:"tenkan_sen"`
	KijunSen    []decimal.Decimal `json:"kijun_sen"`
	SenkouSpanA []decimal.Decimal `json:"senkou_span_a"`
	SenkouSpanB []decimal.Decimal `json:"senkou_span_b"`
	ChikouSpan  []decimal.Decimal `json:"chikou_span"`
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
func (i *Ichimoku) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(IchimokuParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	maxPeriod := max(params.TenkanPeriod, params.KijunPeriod, params.SenkouSpanB)
	minRequired := maxPeriod + params.Displacement

	if n < minRequired {
		output := IchimokuOutput{
			TenkanSen:   make([]decimal.Decimal, 0),
			KijunSen:    make([]decimal.Decimal, 0),
			SenkouSpanA: make([]decimal.Decimal, 0),
			SenkouSpanB: make([]decimal.Decimal, 0),
			ChikouSpan:  make([]decimal.Decimal, 0),
		}
		return utils.StructToMap(output), nil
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

	output := IchimokuOutput{
		TenkanSen:   tenkanSen,
		KijunSen:    kijunSen,
		SenkouSpanA: senkouSpanA,
		SenkouSpanB: senkouSpanB,
		ChikouSpan:  chikouSpan,
	}
	return utils.StructToMap(output), nil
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
