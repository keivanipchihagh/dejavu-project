package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"google.golang.org/protobuf/types/known/structpb"
)

type Rsi struct {
	BaseStrategy[RsiParams]
	indicator *indicators.Rsi
}

type RsiParams struct {
	indicators.RsiParams
	OverboughtThreshold float64 `json:"overbought_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"70"`
	OversoldThreshold   float64 `json:"oversold_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"30"`
}

func NewRsi() *Rsi {
	return &Rsi{
		BaseStrategy: BaseStrategy[RsiParams]{
			Id:          "rsi",
			Name:        "Relative Strength Index Strategy",
			Acronym:     "RSI",
			Description: "RSI strategy generates buy/sell signals based on RSI overbought/oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold", "strategy"},
		},
		indicator: indicators.NewRsi(),
	}
}

func (s *Rsi) Metadata() models.Strategy {
	return models.Strategy{
		Id:          s.Id,
		Name:        s.Name,
		Acronym:     s.Acronym,
		Description: s.Description,
		Category:    s.Category,
		Tags:        s.Tags,
	}
}

func (s *Rsi) ParseParams(reqParams *structpb.Struct) (any, error) {
	return ParseParams[RsiParams](reqParams)
}

// Run generates trading signals based on RSI overbought/oversold conditions
func (s *Rsi) Run(parameters any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error) {
	params, err := ValidateStrategyParams[RsiParams](parameters)
	if err != nil {
		return nil, err
	}

	// Calculate the RSI values using the indicator
	rsiOutput, err := s.indicator.Run(params.RsiParams, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate RSI: %w", err)
	}

	rsiValues := rsiOutput.Rsi
	signals := make([]models.Signal, 0, len(rsiValues))

	// Generate signals based on RSI overbought/oversold conditions
	// RSI calculation reduces the number of values, so we need to align with candlesticks
	rsiPeriod := len(candlesticks) - len(rsiValues)

	for i, rsiValue := range rsiValues {
		// Get the corresponding candlestick
		candlestickIndex := rsiPeriod + i
		if candlestickIndex >= len(candlesticks) {
			continue
		}
		candlestick := candlesticks[candlestickIndex]

		var signalSide models.SignalSide
		var shouldCreateSignal bool

		// Generate sell signal (overbought)
		if rsiValue.GreaterThan(decimal.NewFromFloat(params.OverboughtThreshold)) {
			signalSide = models.SignalSideSell
			shouldCreateSignal = true
		} else if rsiValue.LessThan(decimal.NewFromFloat(params.OversoldThreshold)) {
			// Generate buy signal (oversold)
			signalSide = models.SignalSideBuy
			shouldCreateSignal = true
		}

		// Create a signal only if we have a valid signal condition
		if shouldCreateSignal {
			signal, err := models.NewSignal(signalSide, candlestick.Close, candlestick.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("failed to create signal: %w", err)
			}
			signals = append(signals, *signal)
		}
	}

	return signals, nil
}
