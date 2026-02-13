package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators/rsi"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct {
	RsiArguments
	indicator rsi.Rsi
}

type RsiArguments struct {
	rsi.RsiArguments
	OverboughtThreshold float64 `json:"overbought_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"70"`
	OversoldThreshold   float64 `json:"oversold_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"30"`
}

func NewRsi() *Rsi {
	return &Rsi{
		indicator: rsi.NewRsi(),
	}
}

func (s *Rsi) ParseArguments(arguments *structpb.Struct) (any, error) {
	return utils.ParseArguments[RsiArguments](arguments)
}

func (s *Rsi) Run(arguments any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error) {
	parsedArguments, err := utils.ValidateConfig[RsiArguments](arguments)
	if err != nil {
		return nil, err
	}
	return s.RunTyped(parsedArguments, candlesticks)
}

// Run generates trading signals based on RSI overbought/oversold conditions
func (s *Rsi) RunTyped(arguments RsiArguments, candlesticks []hermesModels.CandleStick) ([]models.Signal, error) {
	args, err := utils.ValidateConfig[RsiArguments](arguments)
	if err != nil {
		return nil, err
	}

	// Calculate the RSI values using the indicator
	rsiOutput, err := s.indicator.RunTyped(args.RsiArguments, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate RSI: %w", err)
	}

	signals := make([]models.Signal, 0, len(rsiOutput.Rsi))
	for i, candlestick := range candlesticks {
		rsiValue := rsiOutput.Rsi[i]

		var orderSide order.OrderSide
		var createSignal bool

		// Sell signal (overbought)
		if rsiValue > args.OverboughtThreshold {
			orderSide = order.OrderSideSell
			createSignal = true
		} else if rsiValue < args.OversoldThreshold {
			// Buy signal (oversold)
			orderSide = order.OrderSideBuy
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
