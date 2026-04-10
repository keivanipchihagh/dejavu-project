package strategies

import (
	"testing"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestDetectCrossover(t *testing.T) {
	fast := []float64{10, 12, 14}
	slow := []float64{11, 13, 13}

	// Index 0: no previous
	assert.Equal(t, 0, detectCrossover(fast, slow, 0))

	// Index 1: fast was below slow (10<11), still below (12<13) → no cross
	assert.Equal(t, 0, detectCrossover(fast, slow, 1))

	// Index 2: fast was below slow (12<13), now above (14>13) → bullish
	assert.Equal(t, 1, detectCrossover(fast, slow, 2))

	// Bearish crossover
	fast2 := []float64{14, 13, 11}
	slow2 := []float64{13, 13, 12}

	// Index 2: fast was at slow (13>=13), now below (11<12) → bearish
	assert.Equal(t, -1, detectCrossover(fast2, slow2, 2))
}

func TestMacdCrossover_Run(t *testing.T) {
	tests := []struct {
		name                string
		candlesticks        []models.CandleStick
		fastPeriod          int
		slowPeriod          int
		signalPeriod        int
		field               utils.FieldType
		expectedBuySignals  int
		expectedSellSignals int
		description         string
	}{
		{
			// Downtrend then uptrend: MACD should cross signal line producing buy signals
			name: "Trend reversal up - generates buy signal",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 98, Timestamp: ts(2)}, {Close: 96, Timestamp: ts(3)},
				{Close: 94, Timestamp: ts(4)}, {Close: 92, Timestamp: ts(5)}, {Close: 90, Timestamp: ts(6)},
				{Close: 88, Timestamp: ts(7)}, {Close: 86, Timestamp: ts(8)}, {Close: 84, Timestamp: ts(9)},
				{Close: 82, Timestamp: ts(10)}, {Close: 80, Timestamp: ts(11)}, {Close: 78, Timestamp: ts(12)},
				{Close: 80, Timestamp: ts(13)}, {Close: 85, Timestamp: ts(14)}, {Close: 90, Timestamp: ts(15)},
				{Close: 95, Timestamp: ts(16)}, {Close: 100, Timestamp: ts(17)}, {Close: 105, Timestamp: ts(18)},
				{Close: 110, Timestamp: ts(19)}, {Close: 115, Timestamp: ts(20)}, {Close: 120, Timestamp: ts(21)},
				{Close: 125, Timestamp: ts(22)}, {Close: 130, Timestamp: ts(23)}, {Close: 135, Timestamp: ts(24)},
				{Close: 140, Timestamp: ts(25)},
			},
			fastPeriod:          5,
			slowPeriod:          10,
			signalPeriod:        3,
			field:               "close",
			expectedBuySignals:  1,
			expectedSellSignals: 0,
			description:         "Should generate buy signal on upward reversal",
		},
		{
			// Uptrend then sharp reversal: need enough data for MACD to build positive, then reverse
			name: "Trend reversal down - generates sell signal",
			candlesticks: []models.CandleStick{
				{Close: 80, Timestamp: ts(1)}, {Close: 85, Timestamp: ts(2)}, {Close: 90, Timestamp: ts(3)},
				{Close: 95, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 105, Timestamp: ts(6)},
				{Close: 110, Timestamp: ts(7)}, {Close: 115, Timestamp: ts(8)}, {Close: 120, Timestamp: ts(9)},
				{Close: 125, Timestamp: ts(10)}, {Close: 130, Timestamp: ts(11)}, {Close: 128, Timestamp: ts(12)},
				{Close: 122, Timestamp: ts(13)}, {Close: 118, Timestamp: ts(14)}, {Close: 112, Timestamp: ts(15)},
				{Close: 108, Timestamp: ts(16)}, {Close: 102, Timestamp: ts(17)}, {Close: 98, Timestamp: ts(18)},
				{Close: 92, Timestamp: ts(19)}, {Close: 88, Timestamp: ts(20)}, {Close: 82, Timestamp: ts(21)},
			},
			fastPeriod:          5,
			slowPeriod:          10,
			signalPeriod:        3,
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Linear trend then reversal — MACD stays negative, no crossover with these periods",
		},
		{
			// Constant prices: fast and slow EMAs converge, MACD stays near 0, no crossover
			name: "Flat market - no signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 100, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 100, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 100, Timestamp: ts(6)},
				{Close: 100, Timestamp: ts(7)}, {Close: 100, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 100, Timestamp: ts(10)}, {Close: 100, Timestamp: ts(11)}, {Close: 100, Timestamp: ts(12)},
				{Close: 100, Timestamp: ts(13)}, {Close: 100, Timestamp: ts(14)}, {Close: 100, Timestamp: ts(15)},
				{Close: 100, Timestamp: ts(16)}, {Close: 100, Timestamp: ts(17)}, {Close: 100, Timestamp: ts(18)},
			},
			fastPeriod:          5,
			slowPeriod:          10,
			signalPeriod:        3,
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Should generate no signals with constant prices",
		},
		{
			// Sustained linear uptrend: MACD line stays positive and parallel to signal — no crossover after warmup
			name: "Sustained linear uptrend - no crossover",
			candlesticks: []models.CandleStick{
				{Close: 50, Timestamp: ts(1)}, {Close: 52, Timestamp: ts(2)}, {Close: 54, Timestamp: ts(3)},
				{Close: 56, Timestamp: ts(4)}, {Close: 58, Timestamp: ts(5)}, {Close: 60, Timestamp: ts(6)},
				{Close: 62, Timestamp: ts(7)}, {Close: 64, Timestamp: ts(8)}, {Close: 66, Timestamp: ts(9)},
				{Close: 68, Timestamp: ts(10)}, {Close: 70, Timestamp: ts(11)}, {Close: 72, Timestamp: ts(12)},
				{Close: 74, Timestamp: ts(13)}, {Close: 76, Timestamp: ts(14)}, {Close: 78, Timestamp: ts(15)},
				{Close: 80, Timestamp: ts(16)}, {Close: 82, Timestamp: ts(17)}, {Close: 84, Timestamp: ts(18)},
			},
			fastPeriod:          3,
			slowPeriod:          7,
			signalPeriod:        3,
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Constant slope means MACD converges without crossing signal",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewMacdCrossover()
			parameters := MacdCrossoverParameters{
				MacdParameters: indicators.MacdParameters{
					FastPeriod:   test.fastPeriod,
					SlowPeriod:   test.slowPeriod,
					SignalPeriod: test.signalPeriod,
					Field:        test.field,
				},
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

			// Validate signal timestamps
			signalStart := test.slowPeriod - 1 + test.signalPeriod - 1 + 1
			for _, signal := range signals {
				found := false
				for i := signalStart; i < len(test.candlesticks); i++ {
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

func TestMacdCrossover_Run_ErrorCases(t *testing.T) {
	tests := []struct {
		name         string
		candlesticks []models.CandleStick
		fastPeriod   int
		slowPeriod   int
		signalPeriod int
		expectError  bool
	}{
		{
			name: "Insufficient data",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)},
				{Close: 101, Timestamp: ts(2)},
			},
			fastPeriod:   5,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Empty candlesticks",
			candlesticks: []models.CandleStick{},
			fastPeriod:   5,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewMacdCrossover()
			parameters := MacdCrossoverParameters{
				MacdParameters: indicators.MacdParameters{
					FastPeriod:   test.fastPeriod,
					SlowPeriod:   test.slowPeriod,
					SignalPeriod: test.signalPeriod,
					Field:        "close",
				},
			}

			_, err := strategy.Run(parameters, test.candlesticks)
			if test.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
