package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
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
func (i *Sma) Run(parameters any, candlesticks []hermesModels.CandleStick) (*SmaOutput, error) {
	params, err := ValidateIndicatorParams[SmaParams](parameters)
	if err != nil {
		return nil, err
	}

	period := params.Period
	sma := make([]decimal.Decimal, len(candlesticks))

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)

	// For each position, calculate SMA using available data
	for i := range values {
		// Determine the start index for the moving average window
		startIndex := i - period + 1
		if startIndex < 0 {
			startIndex = 0
		}
		windowSize := i - startIndex + 1

		// Calculate the sum of the window
		sum := decimal.Zero
		for j := startIndex; j <= i; j++ {
			sum = sum.Add(values[j])
		}

		// Calculate the average
		sma[i] = sum.Div(decimal.NewFromInt(int64(windowSize)))
	}

	return &SmaOutput{Sma: sma}, nil
}
