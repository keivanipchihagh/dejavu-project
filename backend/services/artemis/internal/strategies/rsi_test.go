package strategies

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

// ts converts Unix seconds to time.Time for test candlesticks.
func ts(s int64) time.Time { return time.Unix(s, 0) }

func TestRsi_RunTyped(t *testing.T) {
	tests := []struct {
		name                string
		candlesticks        []models.CandleStick
		period              int
		field               utils.FieldType
		overboughtThreshold float64
		oversoldThreshold   float64
		expectedSignals     int
		expectedBuySignals  int
		expectedSellSignals int
		description         string
	}{
		{
			name: "Strong downtrend then uptrend - generates buy and sell",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 98, Timestamp: ts(2)}, {Close: 96, Timestamp: ts(3)},
				{Close: 94, Timestamp: ts(4)}, {Close: 92, Timestamp: ts(5)}, {Close: 90, Timestamp: ts(6)},
				{Close: 88, Timestamp: ts(7)}, {Close: 86, Timestamp: ts(8)}, {Close: 84, Timestamp: ts(9)},
				{Close: 82, Timestamp: ts(10)}, {Close: 80, Timestamp: ts(11)}, {Close: 78, Timestamp: ts(12)},
				{Close: 76, Timestamp: ts(13)}, {Close: 74, Timestamp: ts(14)}, {Close: 72, Timestamp: ts(15)},
				{Close: 75, Timestamp: ts(16)}, {Close: 80, Timestamp: ts(17)}, {Close: 85, Timestamp: ts(18)},
				{Close: 90, Timestamp: ts(19)}, {Close: 95, Timestamp: ts(20)}, {Close: 100, Timestamp: ts(21)},
				{Close: 105, Timestamp: ts(22)}, {Close: 110, Timestamp: ts(23)}, {Close: 115, Timestamp: ts(24)},
				{Close: 120, Timestamp: ts(25)},
			},
			period:              14,
			field:               "close",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     4, // Actual: 3 buy, 1 sell
			expectedBuySignals:  3,
			expectedSellSignals: 1,
			description:         "Should generate signals during strong trend changes",
		},
		{
			name: "Sideways market - no signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 101, Timestamp: ts(2)}, {Close: 100.5, Timestamp: ts(3)},
				{Close: 100.2, Timestamp: ts(4)}, {Close: 100.8, Timestamp: ts(5)}, {Close: 100.3, Timestamp: ts(6)},
				{Close: 100.6, Timestamp: ts(7)}, {Close: 100.4, Timestamp: ts(8)}, {Close: 100.7, Timestamp: ts(9)},
				{Close: 100.5, Timestamp: ts(10)}, {Close: 100.3, Timestamp: ts(11)}, {Close: 100.6, Timestamp: ts(12)},
				{Close: 100.4, Timestamp: ts(13)}, {Close: 100.5, Timestamp: ts(14)}, {Close: 100.3, Timestamp: ts(15)},
				{Close: 100.6, Timestamp: ts(16)}, {Close: 100.4, Timestamp: ts(17)}, {Close: 100.5, Timestamp: ts(18)},
			},
			period:              14,
			field:               "close",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     0,
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "Should generate no signals in sideways market",
		},
		{
			name: "Sustained uptrend - multiple sell signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 105, Timestamp: ts(2)}, {Close: 110, Timestamp: ts(3)},
				{Close: 115, Timestamp: ts(4)}, {Close: 120, Timestamp: ts(5)}, {Close: 125, Timestamp: ts(6)},
				{Close: 130, Timestamp: ts(7)}, {Close: 135, Timestamp: ts(8)}, {Close: 140, Timestamp: ts(9)},
				{Close: 145, Timestamp: ts(10)}, {Close: 150, Timestamp: ts(11)}, {Close: 155, Timestamp: ts(12)},
				{Close: 160, Timestamp: ts(13)}, {Close: 165, Timestamp: ts(14)}, {Close: 170, Timestamp: ts(15)},
				{Close: 175, Timestamp: ts(16)}, {Close: 180, Timestamp: ts(17)}, {Close: 185, Timestamp: ts(18)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     13,
			expectedBuySignals:  0,
			expectedSellSignals: 13,
			description:         "Should generate multiple sell signals during sustained uptrend",
		},
		{
			name: "Sustained downtrend - multiple buy signals",
			candlesticks: []models.CandleStick{
				{Close: 200, Timestamp: ts(1)}, {Close: 195, Timestamp: ts(2)}, {Close: 190, Timestamp: ts(3)},
				{Close: 185, Timestamp: ts(4)}, {Close: 180, Timestamp: ts(5)}, {Close: 175, Timestamp: ts(6)},
				{Close: 170, Timestamp: ts(7)}, {Close: 165, Timestamp: ts(8)}, {Close: 160, Timestamp: ts(9)},
				{Close: 155, Timestamp: ts(10)}, {Close: 150, Timestamp: ts(11)}, {Close: 145, Timestamp: ts(12)},
				{Close: 140, Timestamp: ts(13)}, {Close: 135, Timestamp: ts(14)}, {Close: 130, Timestamp: ts(15)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     10,
			expectedBuySignals:  10,
			expectedSellSignals: 0,
			description:         "Should generate multiple buy signals during sustained downtrend",
		},
		{
			name: "Aggressive thresholds 55/45",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 102, Timestamp: ts(2)}, {Close: 101, Timestamp: ts(3)},
				{Close: 103, Timestamp: ts(4)}, {Close: 102, Timestamp: ts(5)}, {Close: 104, Timestamp: ts(6)},
				{Close: 103, Timestamp: ts(7)}, {Close: 105, Timestamp: ts(8)}, {Close: 104, Timestamp: ts(9)},
				{Close: 106, Timestamp: ts(10)}, {Close: 105, Timestamp: ts(11)}, {Close: 107, Timestamp: ts(12)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 55.0,
			oversoldThreshold:   45.0,
			expectedSignals:     7, // Actual: 0 buy, 7 sell
			expectedBuySignals:  0,
			expectedSellSignals: 7,
			description:         "Aggressive thresholds generate more signals",
		},
		{
			name: "Conservative thresholds 85/15",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 90, Timestamp: ts(2)}, {Close: 80, Timestamp: ts(3)},
				{Close: 70, Timestamp: ts(4)}, {Close: 60, Timestamp: ts(5)}, {Close: 50, Timestamp: ts(6)},
				{Close: 60, Timestamp: ts(7)}, {Close: 70, Timestamp: ts(8)}, {Close: 80, Timestamp: ts(9)},
				{Close: 90, Timestamp: ts(10)}, {Close: 100, Timestamp: ts(11)}, {Close: 110, Timestamp: ts(12)},
				{Close: 120, Timestamp: ts(13)}, {Close: 130, Timestamp: ts(14)}, {Close: 140, Timestamp: ts(15)},
				{Close: 150, Timestamp: ts(16)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 85.0,
			oversoldThreshold:   15.0,
			expectedSignals:     3, // Actual: 1 buy, 2 sell
			expectedBuySignals:  1,
			expectedSellSignals: 2,
			description:         "Conservative thresholds generate fewer signals",
		},
		{
			name: "Using High field",
			candlesticks: []models.CandleStick{
				{High: 100, Timestamp: ts(1)}, {High: 98, Timestamp: ts(2)}, {High: 96, Timestamp: ts(3)},
				{High: 94, Timestamp: ts(4)}, {High: 92, Timestamp: ts(5)}, {High: 90, Timestamp: ts(6)},
				{High: 92, Timestamp: ts(7)}, {High: 95, Timestamp: ts(8)}, {High: 100, Timestamp: ts(9)},
				{High: 105, Timestamp: ts(10)}, {High: 110, Timestamp: ts(11)}, {High: 115, Timestamp: ts(12)},
			},
			period:              5,
			field:               "high",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     5, // Actual: 2 buy, 3 sell
			expectedBuySignals:  2,
			expectedSellSignals: 3,
			description:         "Should work with High field",
		},
		{
			name: "Minimum data - exactly period + 1",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 95, Timestamp: ts(2)}, {Close: 90, Timestamp: ts(3)},
				{Close: 85, Timestamp: ts(4)}, {Close: 80, Timestamp: ts(5)}, {Close: 75, Timestamp: ts(6)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 70.0,
			oversoldThreshold:   30.0,
			expectedSignals:     1,
			expectedBuySignals:  1,
			expectedSellSignals: 0,
			description:         "Works with minimum data",
		},
		{
			name: "Extreme thresholds - no signals possible",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 110, Timestamp: ts(2)}, {Close: 120, Timestamp: ts(3)},
				{Close: 130, Timestamp: ts(4)}, {Close: 140, Timestamp: ts(5)}, {Close: 150, Timestamp: ts(6)},
				{Close: 160, Timestamp: ts(7)}, {Close: 170, Timestamp: ts(8)}, {Close: 180, Timestamp: ts(9)},
				{Close: 190, Timestamp: ts(10)},
			},
			period:              5,
			field:               "close",
			overboughtThreshold: 100.0,
			oversoldThreshold:   0.0,
			expectedSignals:     0,
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "No signals with impossible thresholds",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewRsi()
			parameters := RsiParameters{
				RsiParameters: indicators.RsiParameters{
					Period: test.period,
					Field:  test.field,
				},
				OverboughtThreshold: test.overboughtThreshold,
				OversoldThreshold:   test.oversoldThreshold,
			}

			signals, err := strategy.Run(parameters, test.candlesticks)
			assert.NoError(t, err, "Strategy should not return error")
			assert.NotNil(t, signals, "Signals should not be nil")

			// Count signal types
			buySignals := 0
			sellSignals := 0
			for _, signal := range signals {
				if signal.Side == models.OrderSideBuy {
					buySignals++
				} else if signal.Side == models.OrderSideSell {
					sellSignals++
				}
			}

			// Validate signal counts
			assert.Equal(t, test.expectedSignals, len(signals),
				"Total signals mismatch: %s", test.description)
			assert.Equal(t, test.expectedBuySignals, buySignals,
				"Buy signals mismatch: %s", test.description)
			assert.Equal(t, test.expectedSellSignals, sellSignals,
				"Sell signals mismatch: %s", test.description)

			// Validate signal timestamps are from valid candlesticks (after period)
			for _, signal := range signals {
				found := false
				for i := test.period; i < len(test.candlesticks); i++ {
					if signal.Timestamp == test.candlesticks[i].Timestamp {
						found = true
						break
					}
				}
				assert.True(t, found, "Signal timestamp should match a candlestick timestamp after period")
			}
		})
	}
}

func TestRsi_RunTyped_ErrorCases(t *testing.T) {
	tests := []struct {
		name         string
		candlesticks []models.CandleStick
		period       int
		field        utils.FieldType
		expectError  bool
		description  string
	}{
		{
			name: "Insufficient data",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)},
				{Close: 101, Timestamp: ts(2)},
			},
			period:      14,
			field:       "close",
			expectError: true,
			description: "Should error with insufficient candlesticks",
		},
		{
			name:         "Empty candlesticks",
			candlesticks: []models.CandleStick{},
			period:       14,
			field:        "close",
			expectError:  true,
			description:  "Should error with empty candlesticks",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewRsi()
			parameters := RsiParameters{
				RsiParameters: indicators.RsiParameters{
					Period: test.period,
					Field:  test.field,
				},
				OverboughtThreshold: 70.0,
				OversoldThreshold:   30.0,
			}

			signals, err := strategy.Run(parameters, test.candlesticks)

			if test.expectError {
				assert.Error(t, err, test.description)
			} else {
				assert.NoError(t, err, test.description)
				assert.NotNil(t, signals)
			}
		})
	}
}
