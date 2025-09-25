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

type BollingerBands struct {
	BaseIndicator[BollingerBandsParams]
}

type BollingerBandsParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	StdDev float64   `json:"std_dev" validate:"gte=0.1,lte=5.0" min:"0.1" max:"5.0" step:"0.1" default:"2.0"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type BollingerBandsOutput struct {
	UpperBand  []decimal.Decimal `json:"upper_band"`
	MiddleBand []decimal.Decimal `json:"middle_band"`
	LowerBand  []decimal.Decimal `json:"lower_band"`
}

func NewBollingerBands() *BollingerBands {
	return &BollingerBands{
		BaseIndicator: BaseIndicator[BollingerBandsParams]{
			Id:          "boll",
			Name:        "Bollinger Bands",
			Acronym:     "BB",
			Description: "Bollinger Bands consist of a middle band (SMA) and upper/lower bands that are standard deviations away from the middle band, indicating volatility and potential support/resistance levels.",
			Category:    "volatility",
			Tags:        []string{"volatility", "support", "resistance", "moving average", "standard deviation"},
		},
	}
}

func (i *BollingerBands) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  BollingerBandsParams{},
	}
}

func (i *BollingerBands) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[BollingerBandsParams](s)
}

// Run calculates the Bollinger Bands for a given set of candlesticks
func (i *BollingerBands) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(BollingerBandsParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	if n < params.Period {
		output := BollingerBandsOutput{
			UpperBand:  make([]decimal.Decimal, 0),
			MiddleBand: make([]decimal.Decimal, 0),
			LowerBand:  make([]decimal.Decimal, 0),
		}
		return utils.StructToMap(output), nil
	}

	// Calculate middle band (SMA)
	middleBand := make([]decimal.Decimal, n-params.Period+1)

	// Calculate first SMA
	sum := decimal.Zero
	for j := 0; j < params.Period; j++ {
		sum = sum.Add(values[j])
	}
	middleBand[0] = sum.Div(decimal.NewFromInt(int64(params.Period)))

	// Calculate subsequent SMAs using sliding window
	for j := params.Period; j < n; j++ {
		sum = sum.Add(values[j]).Sub(values[j-params.Period])
		middleBand[j-params.Period+1] = sum.Div(decimal.NewFromInt(int64(params.Period)))
	}

	// Calculate upper and lower bands
	upperBand := make([]decimal.Decimal, len(middleBand))
	lowerBand := make([]decimal.Decimal, len(middleBand))

	for j := 0; j < len(middleBand); j++ {
		// Calculate standard deviation for this window
		startIdx := j
		endIdx := j + params.Period
		if endIdx > n {
			endIdx = n
		}

		// Calculate variance
		variance := decimal.Zero
		for k := startIdx; k < endIdx; k++ {
			diff := values[k].Sub(middleBand[j])
			variance = variance.Add(diff.Mul(diff))
		}
		variance = variance.Div(decimal.NewFromInt(int64(endIdx - startIdx)))

		// Calculate standard deviation (approximate using square root)
		stdDev := i.approximateSqrt(variance)

		// Calculate bands
		upperBand[j] = middleBand[j].Add(stdDev.Mul(decimal.NewFromFloat(params.StdDev)))
		lowerBand[j] = middleBand[j].Sub(stdDev.Mul(decimal.NewFromFloat(params.StdDev)))
	}

	output := BollingerBandsOutput{
		UpperBand:  upperBand,
		MiddleBand: middleBand,
		LowerBand:  lowerBand,
	}
	return utils.StructToMap(output), nil
}

// approximateSqrt provides an approximation of square root for decimal values
// This is a simplified implementation - in production, you might want to use a more sophisticated method
func (i *BollingerBands) approximateSqrt(value decimal.Decimal) decimal.Decimal {
	// Convert to float64 for sqrt calculation, then back to decimal
	// This is a limitation of the decimal package not having sqrt
	floatVal, _ := value.Float64()
	sqrtVal := math.Sqrt(floatVal)
	return decimal.NewFromFloat(sqrtVal)
}
