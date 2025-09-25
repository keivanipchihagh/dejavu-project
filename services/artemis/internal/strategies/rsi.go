package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermes "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
)

type Rsi struct {
	models.Strategy
	params    RsiParams
	indicator *indicators.Rsi
}

type RsiParams struct {
	indicators.RsiParams
	OverboughtThreshold decimal.Decimal `json:"overbought_threshold" validate:"gt=0"`
	OversoldThreshold   decimal.Decimal `json:"oversold_threshold" validate:"gt=0"`
}

// NewRsi creates a new Relative Strength Index (RSI) strategy
func NewRsi(params RsiParams) (Strategy, error) {
	// Initialize the RSI indicator
	indicator, err := indicators.NewRsi(params.RsiParams)
	if err != nil {
		return nil, err
	}

	return &Rsi{
		Strategy: models.Strategy{
			ID:          "rsi",
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: "The RSI is a momentum oscillator that measures the speed and magnitude of recent price changes to evaluate overbought or oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
		},
		indicator: indicator,
		params:    params,
	}, nil
}

// Calculate generates trading signals based on RSI overbought/oversold conditions
func (s *Rsi) Calculate(candlesticks []*hermes.CandleStick) (signals []*models.Signal, err error) {

	// Get the closing prices of the candlesticks
	values := make([]decimal.Decimal, len(candlesticks))
	for i, candlestick := range candlesticks {
		values[i] = candlestick.Close
	}

	// Calculate the RSI values
	rsiValues, err := s.indicator.Calculate(values)
	if err != nil {
		return signals, fmt.Errorf("failed to calculate RSI: %w", err)
	}

	// Generate signals based on RSI overbought/oversold conditions
	// RSI calculation reduces the number of values, so we need to align with candlesticks
	rsiPeriod := len(values) - len(rsiValues)

	for i, rsiValue := range rsiValues {
		// Get the corresponding candlestick
		candlestickIndex := rsiPeriod + i
		if candlestickIndex >= len(candlesticks) {
			continue
		}
		candlestick := candlesticks[candlestickIndex]

		var signalSide models.SignalSide
		// Generate sell signal (overbought)
		if rsiValue.GreaterThan(s.params.OverboughtThreshold) {
			signalSide = models.SignalSideSell
		} else if rsiValue.LessThan(s.params.OversoldThreshold) {
			// Generate buy signal (oversold)
			signalSide = models.SignalSideBuy
		}

		// Create a new signal with the candlestick's timestamp and close price
		signal, err := models.NewSignal(signalSide, candlestick.Close, candlestick.Timestamp)
		if err != nil {
			return signals, fmt.Errorf("failed to create signal: %w", err)
		}
		signals = append(signals, signal)
	}

	return signals, err
}
