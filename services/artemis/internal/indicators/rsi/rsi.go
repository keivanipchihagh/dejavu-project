package rsi

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct{}

type RsiArguments struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []float64 `json:"rsi"`
}

func NewRsi() Rsi {
	return Rsi{}
}

func (i Rsi) ParseArguments(s *structpb.Struct) (any, error) {
	return utils.ParseArguments[RsiArguments](s)
}

// Run calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) Run(args any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error) {
	parsedArgs, err := utils.ValidateConfig[RsiArguments](args)
	if err != nil {
		return nil, err
	}
	out, err := i.RunTyped(parsedArgs, candlesticks)
	if err != nil {
		return nil, err
	}
	return utils.StructToMapSlices(out), nil
}

// RunTyped calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) RunTyped(args RsiArguments, candlesticks []hermesModels.CandleStick) (*RsiOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, args.Field)
	n := len(values)
	if n < args.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	gains := utils.CalculateGains(values)
	losses := utils.CalculateLosses(values)
	avgGain := utils.Average(gains)
	avgLoss := utils.Average(losses)

	// Initialize the RSI slice
	rsi := make([]float64, n)

	// Calculate the first RSI value
	rsi[args.Period] = calculateRSI(avgGain, avgLoss)

	// Calculate the remaining RSI values
	for j := args.Period + 1; j < n; j++ {
		period := float64(args.Period)
		avgGain = (avgGain*(period-1) + gains[j-1]) / period
		avgLoss = (avgLoss*(period-1) + losses[j-1]) / period
		rsi[j] = calculateRSI(avgGain, avgLoss)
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
