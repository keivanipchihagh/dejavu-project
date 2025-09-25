package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Wma struct {
	BaseIndicator[WmaParams]
}

type WmaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type WmaOutput struct {
	Wma []decimal.Decimal `json:"wma"`
}

func NewWma() *Wma {
	return &Wma{
		BaseIndicator: BaseIndicator[WmaParams]{
			Id:          "wma",
			Name:        "Weighted Moving Average",
			Acronym:     "WMA",
			Description: "The Weighted Moving Average (WMA) assigns different weights to data points, with more recent data receiving higher weights, providing a more responsive indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "weighted"},
		},
	}
}

func (i *Wma) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  WmaParams{},
	}
}

func (i *Wma) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[WmaParams](s)
}

// Run calculates the Weighted Moving Average (WMA) for a given set of candlesticks
func (i *Wma) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(WmaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := WmaOutput{Wma: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Preallocate result slice
	wma := make([]decimal.Decimal, n-period+1)

	// Calculate weights
	weightSum := decimal.Zero
	for j := 1; j <= period; j++ {
		weightSum = weightSum.Add(decimal.NewFromInt(int64(j)))
	}

	// Calculate WMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weight := decimal.NewFromInt(int64(k + 1))
			weightedSum = weightedSum.Add(values[j+k].Mul(weight))
		}
		wma[j] = weightedSum.Div(weightSum)
	}

	output := WmaOutput{Wma: wma}
	return utils.StructToMap(output), nil
}
