package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type SMA struct {
	BaseIndicator[SMAParams]
}

type SMAParams struct {
	Period int `json:"period" validate:"gt=0" min:"2" max:"200" step:"1" default:"20"`
}

func NewSMA() *SMA {
	return &SMA{
		BaseIndicator: BaseIndicator[SMAParams]{
			Id:          "sma",
			Name:        "Simple Moving Average",
			Acronym:     "SMA",
			Description: "The Simple Moving Average (SMA) computes the unweighted mean of the last N values, smoothing out noise to highlight the underlying trend.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average"},
		},
	}
}

func (i *SMA) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  SMAParams{},
	}
}

func (i *SMA) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[SMAParams](s)
}

// Run calculates the Simple Moving Average (SMA) for a given set of values
func (i *SMA) Run(parameters any, values []decimal.Decimal) ([]decimal.Decimal, error) {
	validate := validator.New()
	if err := validate.Struct(parameters); err != nil {
		return nil, err
	}
	params := parameters.(SMAParams)
	period := params.Period
	if len(values) < period {
		return make([]decimal.Decimal, 0), nil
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

	return sma, nil
}
