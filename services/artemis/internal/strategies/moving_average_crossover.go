package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermes "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
)

// MovingAverageCrossover implements a simple strategy that generates signals based on
// price position relative to a moving average (SMA or EMA).
// Price above MA → bullish bias (buy)
// Price below MA → bearish bias (sell/short/avoid longs)
type MovingAverageCrossover struct {
	*strategy
	MA indicators.Indicator
}

// NewMovingAverageCrossover creates a new moving average crossover strategy
func NewMovingAverageCrossover(ma indicators.Indicator) *MovingAverageCrossover {
	return &MovingAverageCrossover{
		strategy: &strategy{
			ID:          "ma_crossover",
			Name:        "Moving Average Crossover",
			Acronym:     "MAC",
			Description: "Generates bullish/bearish signals based on price position relative to a moving average",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "crossover"},
		},
		MA: ma,
	}
}

// Calculate generates trading signals based on price position relative to moving average
// Returns a slice of signals where:
//
//	1.0 = bullish signal (price above MA)
//	-1.0 = bearish signal (price below MA)
func (m *MovingAverageCrossover) Calculate(candlesticks []hermes.CandleStick) ([]models.Signal, error) {

	// Get the closing prices of the candlesticks
	values := make([]decimal.Decimal, len(candlesticks))
	for i, candlestick := range candlesticks {
		values[i] = candlestick.Close
	}

	// Calculate the moving average
	maValues, err := m.MA.Calculate(values)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate moving average: %w", err)
	}

	if len(maValues) == 0 {
		return nil, fmt.Errorf("no moving average values calculated")
	}

	// Generate signals based on price vs MA position
	// We need to align the price values with MA values
	// MA calculation reduces the number of values by (period-1)
	// So we start comparing from the period-1 index of price values
	maPeriod := len(values) - len(maValues)

	var signals []models.Signal
	for i := range maValues {
		priceIndex := maPeriod + i
		if priceIndex >= len(candlesticks) {
			continue
		}

		price := values[priceIndex]
		ma := maValues[i]
		candlestick := candlesticks[priceIndex]

		var signalSide models.SignalSide
		if price.GreaterThan(ma) {
			signalSide = models.SignalSideBuy // Bullish: price above MA
		} else if price.LessThan(ma) {
			signalSide = models.SignalSideSell // Bearish: price below MA
		}

		// Create a new signal with the candlestick's timestamp and close price
		signal, err := models.NewSignal(signalSide, candlestick.Close, candlestick.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to create signal: %w", err)
		}
		signals = append(signals, *signal)
	}

	return signals, nil
}
