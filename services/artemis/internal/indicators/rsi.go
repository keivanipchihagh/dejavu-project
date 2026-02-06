package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct{}

type RsiParams struct {
	Period int       `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []*float64 `json:"rsi"`
}

func NewRsi() *Rsi {
	return &Rsi{}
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
	rsi := make([]*float64, n)

	// For the first period values, set to nil (no RSI calculation available)
	for i := 0; i < params.Period; i++ {
		rsi[i] = nil
	}

	// First RSI value at position period
	firstRsi := calculateRSI(avgGain, avgLoss)
	rsi[params.Period] = &firstRsi

	// Calculate subsequent RSI values using smoothing
	for j := params.Period + 1; j < n; j++ {
		// Update average gain and loss using smoothing
		avgGain = (avgGain*float64(params.Period-1) + gains[j-1]) / float64(params.Period)
		avgLoss = (avgLoss*float64(params.Period-1) + losses[j-1]) / float64(params.Period)

		rsiValue := calculateRSI(avgGain, avgLoss)
		rsi[j] = &rsiValue
	}

	return &RsiOutput{Rsi: rsi}, nil
}

// calculateRSI calculates the RSI from average gain and average loss
func calculateRSI(avgGain, avgLoss float64) float64 {
	// If there are no losses, RSI should be 100
	if avgLoss == 0 {
		return 100
	}
	// If there are no gains, RSI should be 0
	if avgGain == 0 {
		return 0
	}
	rs := avgGain / avgLoss
	rsi := 100 - (100 / (1 + rs))
	return rsi
}
