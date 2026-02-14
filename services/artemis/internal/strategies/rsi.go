package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct {
	RsiArguments
	indicator indicators.Rsi
}

type RsiArguments struct {
	indicators.RsiArguments
	OverboughtThreshold float64 `json:"overbought_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"70"`
	OversoldThreshold   float64 `json:"oversold_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"30"`
}

func NewRsi() *Rsi {
	return &Rsi{
		indicator: indicators.NewRsi(),
	}
}

func (s *Rsi) ParseArguments(arguments *structpb.Struct) (any, error) {
	return utils.ParseArguments[RsiArguments](arguments)
}

func (s *Rsi) Run(arguments any, candlesticks []models.CandleStick) ([]models.Signal, error) {
	parsedArguments, err := utils.ValidateArguments[RsiArguments](arguments)
	if err != nil {
		return nil, err
	}
	return s.RunTyped(parsedArguments, candlesticks)
}

// Fixed strategy - skip indices before we have valid RSI
func (s *Rsi) RunTyped(arguments RsiArguments, candlesticks []models.CandleStick) ([]models.Signal, error) {
	// Calculate the RSI values using the indicator
	rsiOutput, err := s.indicator.RunTyped(arguments.RsiArguments, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate RSI: %w", err)
	}

	signals := make([]models.Signal, 0, len(rsiOutput.Rsi))

	// Start from the period index since RSI is only valid from there
	for i := arguments.Period; i < len(candlesticks); i++ {
		candlestick := candlesticks[i]
		rsiValue := rsiOutput.Rsi[i]

		var orderSide models.OrderSide
		var createSignal bool

		// Sell signal (overbought)
		if rsiValue > arguments.OverboughtThreshold {
			orderSide = models.OrderSideSell
			createSignal = true
		} else if rsiValue < arguments.OversoldThreshold {
			// Buy signal (oversold)
			orderSide = models.OrderSideBuy
			createSignal = true
		}

		// Create a signal
		if createSignal {
			signal, err := models.NewSignal(orderSide, candlestick.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("failed to create signal: %w", err)
			}
			signals = append(signals, *signal)
		}
	}

	return signals, nil
}
