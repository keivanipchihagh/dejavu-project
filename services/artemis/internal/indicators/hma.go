package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Hma struct {
	BaseIndicator[HmaParams]
}

type HmaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type HmaOutput struct {
	Hma []decimal.Decimal `json:"hma"`
}

func NewHma() *Hma {
	return &Hma{
		BaseIndicator: BaseIndicator[HmaParams]{
			Id:          "hma",
			Name:        "Hull Moving Average",
			Acronym:     "HMA",
			Description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "hull", "low lag"},
		},
	}
}

func (i *Hma) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  HmaParams{},
	}
}

func (i *Hma) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[HmaParams](s)
}

// Run calculates the Hull Moving Average (HMA) for a given set of candlesticks
func (i *Hma) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(HmaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := HmaOutput{Hma: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Calculate WMA with period/2
	halfPeriod := period / 2
	if halfPeriod < 1 {
		halfPeriod = 1
	}

	wmaHalf := NewWma()

	wmaHalfResultMap, err := wmaHalf.Run(WmaParams{Period: halfPeriod, Field: params.Field}, candlesticks)
	if err != nil {
		return nil, err
	}
	wmaHalfResult := wmaHalfResultMap["wma"]

	// Calculate WMA with full period
	wmaFull := NewWma()

	wmaFullResultMap, err := wmaFull.Run(WmaParams{Period: period, Field: params.Field}, candlesticks)
	if err != nil {
		return nil, err
	}
	wmaFullResult := wmaFullResultMap["wma"]

	// Calculate raw HMA: 2 * WMA(period/2) - WMA(period)
	rawHMA := make([]decimal.Decimal, len(wmaHalfResult))
	for j := range rawHMA {
		if j < len(wmaFullResult) {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2)).Sub(wmaFullResult[j])
		} else {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2))
		}
	}

	// Calculate final HMA using WMA with sqrt(period)
	sqrtPeriod := int(math.Sqrt(float64(period)))
	if sqrtPeriod < 1 {
		sqrtPeriod = 1
	}

	wmaSqrt := NewWma()

	// Convert rawHMA to candlesticks format for WMA calculation
	rawHMACandlesticks := make([]*hermesModels.CandleStick, len(rawHMA))
	for j, value := range rawHMA {
		rawHMACandlesticks[j] = &hermesModels.CandleStick{Close: value}
	}

	hmaResultMap, err := wmaSqrt.Run(WmaParams{Period: sqrtPeriod, Field: FieldClose}, rawHMACandlesticks)
	if err != nil {
		return nil, err
	}
	hmaResult := hmaResultMap["wma"]

	output := HmaOutput{Hma: hmaResult}
	return utils.StructToMap(output), nil
}
