package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Tma struct {
	BaseIndicator[TmaParams]
}

type TmaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type TmaOutput struct {
	Tma []decimal.Decimal `json:"tma"`
}

func NewTma() *Tma {
	return &Tma{
		BaseIndicator: BaseIndicator[TmaParams]{
			Id:          "tma",
			Name:        "Triangular Moving Average",
			Acronym:     "TMA",
			Description: "The Triangular Moving Average (TMA) applies a triangular weighting to data points, providing a smoother indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triangular"},
		},
	}
}

func (i *Tma) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  TmaParams{},
	}
}

func (i *Tma) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[TmaParams](s)
}

// Run calculates the Triangular Moving Average (TMA) for a given set of candlesticks
func (i *Tma) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(TmaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	period := params.Period
	if n < period {
		output := TmaOutput{Tma: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Calculate triangular weights
	weights := make([]decimal.Decimal, period)
	totalWeight := decimal.Zero

	// Create triangular weights (1, 2, 3, ..., period/2, period/2, ..., 3, 2, 1)
	midPoint := period / 2
	for j := 0; j < period; j++ {
		if j < midPoint {
			weights[j] = decimal.NewFromInt(int64(j + 1))
		} else {
			weights[j] = decimal.NewFromInt(int64(period - j))
		}
		totalWeight = totalWeight.Add(weights[j])
	}

	// Preallocate result slice
	tma := make([]decimal.Decimal, n-period+1)

	// Calculate TMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weightedSum = weightedSum.Add(values[j+k].Mul(weights[k]))
		}
		tma[j] = weightedSum.Div(totalWeight)
	}

	output := TmaOutput{Tma: tma}
	return utils.StructToMap(output), nil
}
