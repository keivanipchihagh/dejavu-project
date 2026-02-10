package rsi

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct{}

type RsiConfig struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []float64 `json:"rsi"`
}

func NewRsi() Rsi {
	return Rsi{}
}

func (i Rsi) ParseConfig(s *structpb.Struct) (any, error) {
	return utils.ParseParams[RsiConfig](s)
}

// Run calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) Run(parameters any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error) {
	params, err := utils.ValidateIndicatorParams[RsiConfig](parameters)
	if err != nil {
		return nil, err
	}
	out, err := i.RunTyped(params, candlesticks)
	if err != nil {
		return nil, err
	}
	return utils.StructToMapSlices(out), nil
}

// RunTyped calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) RunTyped(params RsiConfig, candlesticks []hermesModels.CandleStick) (*RsiOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, params.Field)
	n := len(values)
	if n < params.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	gains := utils.CalculateGains(values)
	losses := utils.CalculateLosses(values)
	avgGain := utils.Average(gains)
	avgLoss := utils.Average(losses)

	// Initialize the RSI slice with nil values for the first period elements
	// rsi[0, params.Period) are nil
	rsi := make([]float64, n-params.Period)

	// Calculate the first RSI value
	// rsi[params.Period] is calculated
	firstRsi := calculateRSI(avgGain, avgLoss)
	rsi[0] = firstRsi

	// Calculate the remaining RSI values
	// rsi[params.Period + 1, n) are calculated
	for j := 1; j < n-params.Period; j++ {
		period := float64(params.Period)
		avgGain = (avgGain*(period-1) + gains[j-1]) / period
		avgLoss = (avgLoss*(period-1) + losses[j-1]) / period
		rsiValue := calculateRSI(avgGain, avgLoss)
		rsi[j] = rsiValue
	}
	return &RsiOutput{Rsi: rsi}, nil
}

// calculateRSI calculates the RSI value from average gain and average loss.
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
