package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct{}

type RsiParameters struct {
	Period int             `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
	Field  utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

type RsiOutput struct {
	Rsi []float64 `json:"rsi"`
}

func NewRsi() Rsi {
	return Rsi{}
}

func (i Rsi) ParseParameters(s *structpb.Struct) (any, error) {
	return utils.ParseParameters[RsiParameters](s)
}

// Run calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) Run(parameters any, candlesticks []models.CandleStick) (map[string][]float64, error) {
	parsedParameters, err := utils.ValidateParameters[RsiParameters](parameters)
	if err != nil {
		return nil, err
	}
	out, err := i.RunTyped(parsedParameters, candlesticks)
	if err != nil {
		return nil, err
	}
	return utils.StructToMapSlices(out), nil
}

// RunTyped calculates the RSI values for the given parameters and candlesticks.
func (i Rsi) RunTyped(parameters RsiParameters, candlesticks []models.CandleStick) (*RsiOutput, error) {
	values := utils.ExtractFieldValues(candlesticks, parameters.Field)
	n := len(values)
	if n < parameters.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	gains := CalculateGains(values)
	losses := CalculateLosses(values)

	// Initialize the RSI slice
	rsi := make([]float64, n)

	// Calculate the first RSI value
	avgGain := utils.Average(gains[:parameters.Period])
	avgLoss := utils.Average(losses[:parameters.Period])
	rsi[parameters.Period] = calculateRSI(avgGain, avgLoss)

	// Calculate the remaining RSI values
	for j := parameters.Period + 1; j < n; j++ {
		period := float64(parameters.Period)
		avgGain = (avgGain*(period-1) + gains[j-1]) / period
		avgLoss = (avgLoss*(period-1) + losses[j-1]) / period
		rsi[j] = calculateRSI(avgGain, avgLoss)
	}
	return &RsiOutput{Rsi: rsi}, nil
}

// CalculateGains returns the absolute values of positive changes
func CalculateGains(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] < 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] > 0.0 {
			// Convert positive changes to positive values for gain calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
}

// CalculateLosses returns the absolute values of negative changes
func CalculateLosses(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{}
	}
	changes := make([]float64, len(values)-1)
	for j := 1; j < len(values); j++ {
		changes[j-1] = values[j] - values[j-1]
		if changes[j-1] > 0.0 {
			changes[j-1] = 0.0
		} else if changes[j-1] < 0.0 {
			// Convert negative changes to positive values for loss calculation
			changes[j-1] = math.Abs(changes[j-1])
		}
	}
	return changes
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
