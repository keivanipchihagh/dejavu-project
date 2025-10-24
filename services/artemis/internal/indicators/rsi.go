package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct {
	BaseIndicator[RsiParams]
}

type RsiParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []*decimal.Decimal `json:"rsi"`
}

func NewRsi() *Rsi {
	return &Rsi{
		BaseIndicator: BaseIndicator[RsiParams]{
			Id:          "rsi",
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: "The RSI is a momentum oscillator that measures the speed and magnitude of recent price changes to evaluate overbought or oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
		},
	}
}

func (i *Rsi) Metadata() models.Indicator {
	return models.Indicator{
		Id:          i.Id,
		Name:        i.Name,
		Acronym:     i.Acronym,
		Description: i.Description,
		Category:    i.Category,
		Tags:        i.Tags,
		Parameters:  RsiParams{},
	}
}

func (i *Rsi) ParseParams(s *structpb.Struct) (any, error) {
	return ParseParams[RsiParams](s)
}

// Run calculates the Relative Strength Index (RSI) for a given set of candlesticks
func (i *Rsi) Run(parameters any, candlesticks []hermesModels.CandleStick) (*RsiOutput, error) {
	params, err := ValidateIndicatorParams[RsiParams](parameters)
	if err != nil {
		return nil, err
	}

	// Extract values from candlesticks based on the specified field
	values := ExtractFieldValues(candlesticks, params.Field)

	n := len(values)
	if n < params.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	// Separate gains and losses
	gains := utils.CalculateGains(values)
	losses := utils.CalculateLosses(values)

	// Calculate initial average gain and loss
	avgGain := utils.Average(gains)
	avgLoss := utils.Average(losses)

	// Calculate RSI values - output should match input candlesticks length
	rsi := make([]*decimal.Decimal, n)

	// For the first period values, set to nil (no RSI calculation available)
	for i := 0; i < params.Period; i++ {
		rsi[i] = nil
	}

	// First RSI value at position period
	firstRsi := i.calculateRSI(avgGain, avgLoss)
	rsi[params.Period] = &firstRsi

	// Calculate subsequent RSI values using smoothing
	for j := params.Period + 1; j < n; j++ {
		// Update average gain and loss using smoothing
		avgGain = avgGain.Mul(decimal.NewFromInt(int64(params.Period - 1))).Add(gains[j-1]).Div(decimal.NewFromInt(int64(params.Period)))
		avgLoss = avgLoss.Mul(decimal.NewFromInt(int64(params.Period - 1))).Add(losses[j-1]).Div(decimal.NewFromInt(int64(params.Period)))

		rsiValue := i.calculateRSI(avgGain, avgLoss)
		rsi[j] = &rsiValue
	}

	return &RsiOutput{Rsi: rsi}, nil
}

// calculateRSI calculates the RSI from average gain and average loss
func (i *Rsi) calculateRSI(avgGain, avgLoss decimal.Decimal) decimal.Decimal {
	// Handle edge cases
	if avgLoss.Equal(decimal.Zero) {
		// If there are no losses, RSI should be 100
		return decimal.NewFromInt(100)
	}

	if avgGain.Equal(decimal.Zero) {
		// If there are no gains, RSI should be 0
		return decimal.Zero
	}

	// Calculate Relative Strength (RS)
	rs := avgGain.Div(avgLoss)

	// Calculate RSI using the formula: RSI = 100 - (100 / (1 + RS))
	// This ensures RSI is always between 0 and 100
	rsi := decimal.NewFromInt(100).Sub(decimal.NewFromInt(100).Div(decimal.NewFromInt(1).Add(rs)))

	return rsi
}
