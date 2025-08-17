package mock

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
)

func CreateMockData(nSamples int, startPrice float64, Std float64) []models.CandleStick {

	// Starting timestamp
	startTime := time.Now().Add(-time.Duration(nSamples) * time.Hour)

	// Generate random returns with higher volatility
	returns := make([]float64, nSamples)
	for i := range nSamples {
		returns[i] = rand.NormFloat64() * Std
	}

	// Generate price series using cumulative returns
	prices := make([]float64, nSamples)
	cumulativeReturn := 0.0
	for i := range nSamples {
		cumulativeReturn += returns[i]
		prices[i] = startPrice * math.Exp(cumulativeReturn)
	}

	// Generate candlestick data
	candlesticks := make([]models.CandleStick, nSamples)

	for i := range nSamples {
		// Random multipliers
		highMultiplier := 1 + (rand.Float64()*0.04 + 0.01)
		lowMultiplier := 1 - (rand.Float64()*0.04 + 0.01)
		openMultiplier := 1 + (rand.Float64()*0.04 - 0.02)
		// Random price
		open := decimal.NewFromFloat(prices[i] * openMultiplier)
		high := decimal.NewFromFloat(prices[i] * highMultiplier)
		low := decimal.NewFromFloat(prices[i] * lowMultiplier)
		close := decimal.NewFromFloat(prices[i])
		volume := decimal.NewFromInt(rand.Int64N(9000) + 1000)
		numberOfTrades := rand.Int64N(100) + 100

		candlesticks[i] = models.CandleStick{
			Timestamp:      startTime.Add(time.Duration(i) * time.Hour),
			EventTime:      startTime.Add(time.Duration(i) * time.Hour),
			Broker:         "mock",
			Symbol:         "mock",
			Interval:       "mock",
			Open:           open,
			High:           high,
			Low:            low,
			Close:          close,
			Volume:         volume,
			NumberOfTrades: numberOfTrades,
		}
	}
	return candlesticks
}
