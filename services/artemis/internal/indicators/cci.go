package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Cci struct {
	BaseIndicator[CciParams]
}

type CciParams struct {
	Period int `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
}

type CciOutput struct {
	Cci []decimal.Decimal `json:"cci"`
}

func NewCci() *Cci {
	return &Cci{
		BaseIndicator: BaseIndicator[CciParams]{
			Id:          "cci",
			Name:        "Commodity Channel Index",
			Acronym:     "CCI",
			Description: "The Commodity Channel Index (CCI) measures the current price level relative to an average price level over a given time period, identifying cyclical trends and overbought/oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold", "cyclical"},
		},
	}
}

func (i *Cci) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  CciParams{},
	}
}

func (i *Cci) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[CciParams](s)
}

// Run calculates the Commodity Channel Index (CCI) for a given set of candlesticks
func (i *Cci) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(CciParams)

	// Extract values from candlesticks based on the specified field
	// CCI typically uses high, low, and close prices
	highs := ExtractFieldValues(candlesticks, FieldHigh)
	lows := ExtractFieldValues(candlesticks, FieldLow)
	closes := ExtractFieldValues(candlesticks, FieldClose)

	// Calculate typical prices (HLC/3)
	typicalPrices := make([]decimal.Decimal, len(candlesticks))
	for j := range typicalPrices {
		typicalPrices[j] = highs[j].Add(lows[j]).Add(closes[j]).Div(decimal.NewFromInt(3))
	}
	n := len(typicalPrices)
	if n < params.Period {
		output := CciOutput{Cci: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Preallocate result slice
	cci := make([]decimal.Decimal, n-params.Period+1)

	// Calculate CCI for each period
	for j := 0; j <= n-params.Period; j++ {
		// Use typical prices (HLC/3) for CCI calculation
		window := typicalPrices[j : j+params.Period]

		// Calculate Simple Moving Average (SMA) of typical prices
		sum := decimal.Zero
		for _, price := range window {
			sum = sum.Add(price)
		}
		sma := sum.Div(decimal.NewFromInt(int64(params.Period)))

		// Calculate Mean Deviation
		meanDeviation := decimal.Zero
		for _, price := range window {
			deviation := price.Sub(sma).Abs()
			meanDeviation = meanDeviation.Add(deviation)
		}
		meanDeviation = meanDeviation.Div(decimal.NewFromInt(int64(params.Period)))

		// Calculate CCI
		// CCI = (TP - SMA) / (0.015 * Mean Deviation)
		if meanDeviation.Equal(decimal.Zero) {
			cci[j] = decimal.Zero
		} else {
			// 0.015 is the constant factor used in CCI calculation
			constant := decimal.NewFromFloat(0.015)
			denominator := constant.Mul(meanDeviation)
			cci[j] = typicalPrices[j+params.Period-1].Sub(sma).Div(denominator)
		}
	}

	output := CciOutput{Cci: cci}
	return utils.StructToMap(output), nil
}
