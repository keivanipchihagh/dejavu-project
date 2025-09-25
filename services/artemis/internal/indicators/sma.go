package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Sma struct {
	BaseIndicator[SmaParams]
}

type SmaParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type SmaOutput struct {
	Sma []decimal.Decimal `json:"sma"`
}

func NewSma() *Sma {
	return &Sma{
		BaseIndicator: BaseIndicator[SmaParams]{
			Id:          "sma",
			Name:        "Simple Moving Average",
			Acronym:     "SMA",
			Description: "The Simple Moving Average (SMA) computes the unweighted mean of the last N values, smoothing out noise to highlight the underlying trend.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average"},
		},
	}
}

func (i *Sma) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  SmaParams{},
	}
}

func (i *Sma) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[SmaParams](s)
}

// Run calculates the Simple Moving Average (SMA) for a given set of candlesticks
func (i *Sma) Run(parameters any, candlesticks []*hermesModels.CandleStick) (map[string][]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(SmaParams)

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)

	period := params.Period
	if len(values) < period {
		output := SmaOutput{Sma: make([]decimal.Decimal, 0)}
		return utils.StructToMap(output), nil
	}

	// Preallocate result slice: one average per full window.
	sma := make([]decimal.Decimal, len(values)-period+1)

	// Compute the sum of the first window.
	sum := decimal.Zero
	for j := 0; j < period; j++ {
		sum = sum.Add(values[j])
	}
	sma[0] = sum.Div(decimal.NewFromInt(int64(period)))

	// Slide the window across the rest of the values.
	for j := period; j < len(values); j++ {
		sum = sum.Add(values[j]).Sub(values[j-period])
		sma[j-period+1] = sum.Div(decimal.NewFromInt(int64(period)))
	}

	output := SmaOutput{Sma: sma}
	return utils.StructToMap(output), nil
}
