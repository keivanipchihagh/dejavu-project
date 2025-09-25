package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Atr struct {
	BaseIndicator[AtrParams]
}

type AtrParams struct {
	Period int `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
}

type AtrOutput struct {
	Atr []decimal.Decimal `json:"atr"`
}

func NewAtr() *Atr {
	return &Atr{
		BaseIndicator: BaseIndicator[AtrParams]{
			Id:          "atr",
			Name:        "Average True Range",
			Acronym:     "ATR",
			Description: "The Average True Range (ATR) measures market volatility by decomposing the entire range of an asset price for that period, providing insight into the degree of price volatility.",
			Category:    "volatility",
			Tags:        []string{"volatility", "range", "trend"},
		},
	}
}

func (i *Atr) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  AtrParams{},
	}
}

func (i *Atr) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[AtrParams](s)
}

// Run calculates the Average True Range (ATR) for a given set of candlesticks
func (i *Atr) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(AtrParams)
	n := len(candlesticks)
	if n < params.Period+1 {
		output := AtrOutput{Atr: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Calculate True Range for each candlestick
	// True Range = max(high-low, |high-prev_close|, |low-prev_close|)
	trueRanges := make([]decimal.Decimal, n-1)
	for j := 1; j < n; j++ {
		current := candlesticks[j]
		previous := candlesticks[j-1]

		// high - low
		hl := current.High.Sub(current.Low)

		// |high - prev_close|
		hpc := current.High.Sub(previous.Close).Abs()

		// |low - prev_close|
		lpc := current.Low.Sub(previous.Close).Abs()

		// True Range is the maximum of the three
		trueRanges[j-1] = hl
		if hpc.GreaterThan(trueRanges[j-1]) {
			trueRanges[j-1] = hpc
		}
		if lpc.GreaterThan(trueRanges[j-1]) {
			trueRanges[j-1] = lpc
		}
	}

	// Preallocate result slice
	atr := make([]decimal.Decimal, n-params.Period)

	// Calculate initial ATR as SMA of first 'period' true ranges
	sum := decimal.Zero
	for j := 0; j < params.Period; j++ {
		sum = sum.Add(trueRanges[j])
	}
	atr[0] = sum.Div(decimal.NewFromInt(int64(params.Period)))

	// Calculate subsequent ATR values using Wilder's smoothing
	for j := params.Period; j < n-1; j++ {
		idx := j - params.Period + 1

		// Apply Wilder's smoothing: (prev * (period-1) + current) / period
		prevATR := atr[idx-1].Mul(decimal.NewFromInt(int64(params.Period - 1)))
		currentTR := trueRanges[j]

		atr[idx] = prevATR.Add(currentTR).Div(decimal.NewFromInt(int64(params.Period)))
	}

	output := AtrOutput{Atr: atr}
	return utils.StructToMap(output), nil
}
