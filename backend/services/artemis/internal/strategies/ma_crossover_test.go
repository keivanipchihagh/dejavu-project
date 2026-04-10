package strategies

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestMaCrossover_Run(t *testing.T) {
	tests := []struct {
		name                string
		candlesticks        []models.CandleStick
		fastPeriod          int
		slowPeriod          int
		maType              string
		field               utils.FieldType
		expectedBuySignals  int
		expectedSellSignals int
		description         string
	}{
		{
			// Downtrend into uptrend: fast MA crosses above slow MA → buy
			name: "Trend reversal up with SMA",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 98, Timestamp: ts(2)}, {Close: 96, Timestamp: ts(3)},
				{Close: 94, Timestamp: ts(4)}, {Close: 92, Timestamp: ts(5)}, {Close: 90, Timestamp: ts(6)},
				{Close: 92, Timestamp: ts(7)}, {Close: 95, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 105, Timestamp: ts(10)}, {Close: 110, Timestamp: ts(11)}, {Close: 115, Timestamp: ts(12)},
				{Close: 120, Timestamp: ts(13)}, {Close: 125, Timestamp: ts(14)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			maType:              "sma",
			field:               "close",
			expectedBuySignals:  1,
			expectedSellSignals: 0,
			description:         "Should generate buy signal when fast SMA crosses above slow SMA",
		},
		{
			// Same scenario with EMA
			name: "Trend reversal up with EMA",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 98, Timestamp: ts(2)}, {Close: 96, Timestamp: ts(3)},
				{Close: 94, Timestamp: ts(4)}, {Close: 92, Timestamp: ts(5)}, {Close: 90, Timestamp: ts(6)},
				{Close: 92, Timestamp: ts(7)}, {Close: 95, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 105, Timestamp: ts(10)}, {Close: 110, Timestamp: ts(11)}, {Close: 115, Timestamp: ts(12)},
				{Close: 120, Timestamp: ts(13)}, {Close: 125, Timestamp: ts(14)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			maType:              "ema",
			field:               "close",
			expectedBuySignals:  1,
			expectedSellSignals: 0,
			description:         "Should generate buy signal when fast EMA crosses above slow EMA",
		},
		{
			// Uptrend into downtrend: fast MA crosses below slow MA → sell
			name: "Trend reversal down with SMA",
			candlesticks: []models.CandleStick{
				{Close: 90, Timestamp: ts(1)}, {Close: 95, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 105, Timestamp: ts(4)}, {Close: 110, Timestamp: ts(5)}, {Close: 115, Timestamp: ts(6)},
				{Close: 120, Timestamp: ts(7)}, {Close: 118, Timestamp: ts(8)}, {Close: 112, Timestamp: ts(9)},
				{Close: 105, Timestamp: ts(10)}, {Close: 100, Timestamp: ts(11)}, {Close: 95, Timestamp: ts(12)},
				{Close: 90, Timestamp: ts(13)}, {Close: 85, Timestamp: ts(14)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			maType:              "sma",
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 1,
			description:         "Should generate sell signal when fast SMA crosses below slow SMA",
		},
		{
			// Constant prices: both MAs converge to same value, no crossovers
			name: "Flat market - no signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 100, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 100, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 100, Timestamp: ts(6)},
				{Close: 100, Timestamp: ts(7)}, {Close: 100, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 100, Timestamp: ts(10)}, {Close: 100, Timestamp: ts(11)}, {Close: 100, Timestamp: ts(12)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			maType:              "sma",
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Should generate no signals with constant prices",
		},
		{
			// Linear sustained uptrend: fast MA is always above slow MA (constant slope), no crossover
			name: "Sustained linear uptrend - no crossover",
			candlesticks: []models.CandleStick{
				{Close: 50, Timestamp: ts(1)}, {Close: 52, Timestamp: ts(2)}, {Close: 54, Timestamp: ts(3)},
				{Close: 56, Timestamp: ts(4)}, {Close: 58, Timestamp: ts(5)}, {Close: 60, Timestamp: ts(6)},
				{Close: 62, Timestamp: ts(7)}, {Close: 64, Timestamp: ts(8)}, {Close: 66, Timestamp: ts(9)},
				{Close: 68, Timestamp: ts(10)}, {Close: 70, Timestamp: ts(11)}, {Close: 72, Timestamp: ts(12)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			maType:              "ema",
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Constant slope means fast MA stays above slow MA — no crossover",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewMaCrossover()
			parameters := MaCrossoverParameters{
				FastPeriod: test.fastPeriod,
				SlowPeriod: test.slowPeriod,
				MaType:     test.maType,
				Field:      test.field,
			}

			signals, err := strategy.Run(parameters, test.candlesticks)
			assert.NoError(t, err, "Strategy should not return error")
			assert.NotNil(t, signals, "Signals should not be nil")

			buySignals := 0
			sellSignals := 0
			for _, signal := range signals {
				if signal.Side == models.OrderSideBuy {
					buySignals++
				} else if signal.Side == models.OrderSideSell {
					sellSignals++
				}
			}

			assert.Equal(t, test.expectedBuySignals, buySignals,
				"Buy signals mismatch: %s", test.description)
			assert.Equal(t, test.expectedSellSignals, sellSignals,
				"Sell signals mismatch: %s", test.description)

			// All signals should be after the slow period warmup
			for _, signal := range signals {
				found := false
				for i := test.slowPeriod; i < len(test.candlesticks); i++ {
					if signal.Timestamp == test.candlesticks[i].Timestamp {
						found = true
						break
					}
				}
				assert.True(t, found, "Signal timestamp should be after warmup period")
			}
		})
	}
}

func TestMaCrossover_Run_ErrorCases(t *testing.T) {
	tests := []struct {
		name         string
		candlesticks []models.CandleStick
		fastPeriod   int
		slowPeriod   int
		maType       string
		expectError  bool
		description  string
	}{
		{
			name: "Insufficient data",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)},
				{Close: 101, Timestamp: ts(2)},
			},
			fastPeriod:  3,
			slowPeriod:  7,
			maType:      "sma",
			expectError: true,
			description: "Should error with insufficient candlesticks",
		},
		{
			name:         "Empty candlesticks",
			candlesticks: []models.CandleStick{},
			fastPeriod:   3,
			slowPeriod:   7,
			maType:       "sma",
			expectError:  true,
			description:  "Should error with empty candlesticks",
		},
		{
			name: "Fast period >= slow period",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 101, Timestamp: ts(2)}, {Close: 102, Timestamp: ts(3)},
				{Close: 103, Timestamp: ts(4)}, {Close: 104, Timestamp: ts(5)}, {Close: 105, Timestamp: ts(6)},
				{Close: 106, Timestamp: ts(7)}, {Close: 107, Timestamp: ts(8)}, {Close: 108, Timestamp: ts(9)},
				{Close: 109, Timestamp: ts(10)},
			},
			fastPeriod:  7,
			slowPeriod:  3,
			maType:      "sma",
			expectError: true,
			description: "Should error when fast period >= slow period",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewMaCrossover()
			parameters := MaCrossoverParameters{
				FastPeriod: test.fastPeriod,
				SlowPeriod: test.slowPeriod,
				MaType:     test.maType,
				Field:      "close",
			}

			_, err := strategy.Run(parameters, test.candlesticks)
			if test.expectError {
				assert.Error(t, err, test.description)
			} else {
				assert.NoError(t, err, test.description)
			}
		})
	}
}
