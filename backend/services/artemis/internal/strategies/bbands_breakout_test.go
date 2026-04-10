package strategies

import (
	"testing"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestCheckBandCross(t *testing.T) {
	// Cross below lower band → buy
	assert.Equal(t, 1, checkBandCross(100, 89, 110, 90))

	// Cross above upper band → sell
	assert.Equal(t, -1, checkBandCross(100, 111, 110, 90))

	// No cross (stays inside)
	assert.Equal(t, 0, checkBandCross(100, 105, 110, 90))

	// Already below lower, stays below → no new cross
	assert.Equal(t, 0, checkBandCross(85, 88, 110, 90))

	// Already above upper, stays above → no new cross
	assert.Equal(t, 0, checkBandCross(115, 112, 110, 90))
}

func TestBbandsBreakout_Run(t *testing.T) {
	tests := []struct {
		name                string
		candlesticks        []models.CandleStick
		period              int
		stdDevMul           float64
		field               utils.FieldType
		expectedBuySignals  int
		expectedSellSignals int
		description         string
	}{
		{
			// Steady market then a large drop. The spike widens the band at that bar,
			// but the _previous_ bar was within the pre-spike band. We use a longer
			// steady region so the band at the spike bar is still narrow enough.
			name: "Price drops below lower band - buy signal",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 100, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 100, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 100, Timestamp: ts(6)},
				{Close: 100, Timestamp: ts(7)}, {Close: 100, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 100, Timestamp: ts(10)},
				{Close: 80, Timestamp: ts(11)}, // Huge drop — even with widened band, still below lower
			},
			period:              5,
			stdDevMul:           1.0,
			field:               "close",
			expectedBuySignals:  1,
			expectedSellSignals: 0,
			description:         "Should generate buy signal when price drops far below lower band",
		},
		{
			// Same idea but upward spike
			name: "Price spikes above upper band - sell signal",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 100, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 100, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 100, Timestamp: ts(6)},
				{Close: 100, Timestamp: ts(7)}, {Close: 100, Timestamp: ts(8)}, {Close: 100, Timestamp: ts(9)},
				{Close: 100, Timestamp: ts(10)},
				{Close: 120, Timestamp: ts(11)}, // Huge spike — still above upper band
			},
			period:              5,
			stdDevMul:           1.0,
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 1,
			description:         "Should generate sell signal when price spikes far above upper band",
		},
		{
			// Constant prices: std dev = 0, bands = middle line, no crossings
			name: "Flat market - no signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 100, Timestamp: ts(2)}, {Close: 100, Timestamp: ts(3)},
				{Close: 100, Timestamp: ts(4)}, {Close: 100, Timestamp: ts(5)}, {Close: 100, Timestamp: ts(6)},
				{Close: 100, Timestamp: ts(7)}, {Close: 100, Timestamp: ts(8)},
			},
			period:              5,
			stdDevMul:           2.0,
			field:               "close",
			expectedBuySignals:  0,
			expectedSellSignals: 0,
			description:         "No signals when price is constant",
		},
		{
			// Narrow std dev multiplier with volatile data
			name: "Narrow bands - more signals",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)}, {Close: 102, Timestamp: ts(2)}, {Close: 98, Timestamp: ts(3)},
				{Close: 103, Timestamp: ts(4)}, {Close: 97, Timestamp: ts(5)},
				{Close: 105, Timestamp: ts(6)}, {Close: 95, Timestamp: ts(7)},
				{Close: 106, Timestamp: ts(8)},
			},
			period:              3,
			stdDevMul:           0.5,
			field:               "close",
			expectedBuySignals:  2,
			expectedSellSignals: 3,
			description:         "Narrow bands produce more signals with volatile prices",
		},
		{
			// Using high field with huge spike
			name: "Using High field",
			candlesticks: []models.CandleStick{
				{High: 100, Timestamp: ts(1)}, {High: 100, Timestamp: ts(2)}, {High: 100, Timestamp: ts(3)},
				{High: 100, Timestamp: ts(4)}, {High: 100, Timestamp: ts(5)}, {High: 100, Timestamp: ts(6)},
				{High: 100, Timestamp: ts(7)}, {High: 100, Timestamp: ts(8)}, {High: 100, Timestamp: ts(9)},
				{High: 100, Timestamp: ts(10)},
				{High: 120, Timestamp: ts(11)},
			},
			period:              5,
			stdDevMul:           1.0,
			field:               "high",
			expectedBuySignals:  0,
			expectedSellSignals: 1,
			description:         "Should work with high field",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewBbandsBreakout()
			parameters := BbandsBreakoutParameters{
				BbandsParameters: indicators.BbandsParameters{
					Period:    test.period,
					StdDevMul: test.stdDevMul,
					Field:     test.field,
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

			// All signals should have timestamps after warmup
			for _, signal := range signals {
				found := false
				for i := test.period; i < len(test.candlesticks); i++ {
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

func TestBbandsBreakout_Run_ErrorCases(t *testing.T) {
	tests := []struct {
		name         string
		candlesticks []models.CandleStick
		period       int
		expectError  bool
	}{
		{
			name: "Insufficient data",
			candlesticks: []models.CandleStick{
				{Close: 100, Timestamp: ts(1)},
				{Close: 101, Timestamp: ts(2)},
			},
			period:      5,
			expectError: true,
		},
		{
			name:         "Empty candlesticks",
			candlesticks: []models.CandleStick{},
			period:       5,
			expectError:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			strategy := NewBbandsBreakout()
			parameters := BbandsBreakoutParameters{
				BbandsParameters: indicators.BbandsParameters{
					Period:    test.period,
					StdDevMul: 2.0,
					Field:     "close",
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
