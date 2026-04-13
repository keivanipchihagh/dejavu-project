package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestMacd_Run(t *testing.T) {
	t.Parallel()
	// 30 candles with linearly increasing close prices
	candles := make([]models.CandleStick, 30)
	for i := range candles {
		candles[i] = models.CandleStick{Close: float64(10 + i)}
	}

	tests := []struct {
		name         string
		candles      []models.CandleStick
		fastPeriod   int
		slowPeriod   int
		signalPeriod int
		field        utils.FieldType
		expectedErr  error
	}{
		{
			name:         "standard 12/26/9",
			candles:      candles,
			fastPeriod:   12,
			slowPeriod:   26,
			signalPeriod: 9,
			field:        "close",
		},
		{
			name:         "small periods 3/5/3",
			candles:      candles[:10],
			fastPeriod:   3,
			slowPeriod:   5,
			signalPeriod: 3,
			field:        "close",
		},
		{
			name:         "insufficient candles",
			candles:      candles[:4],
			fastPeriod:   3,
			slowPeriod:   5,
			signalPeriod: 3,
			field:        "close",
			expectedErr:  pkg.ErrInsufficientCandles,
		},
		{
			name:         "fast >= slow is invalid",
			candles:      candles,
			fastPeriod:   12,
			slowPeriod:   12,
			signalPeriod: 9,
			field:        "close",
			expectedErr:  pkg.ErrInvalidParameters,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			macd := NewMacd()
			params := MacdParameters{
				FastPeriod:   test.fastPeriod,
				SlowPeriod:   test.slowPeriod,
				SignalPeriod: test.signalPeriod,
				Field:        test.field,
			}
			output, err := macd.Run(params, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.Macd, len(test.candles))
			assert.Len(t, output.Signal, len(test.candles))
			assert.Len(t, output.Histogram, len(test.candles))
		})
	}
}

func TestMacd_Values(t *testing.T) {
	t.Parallel()
	// 10 candles, fast=3, slow=5, signal=3
	candles := []models.CandleStick{
		{Close: 10}, {Close: 11}, {Close: 12}, {Close: 13}, {Close: 14},
		{Close: 15}, {Close: 16}, {Close: 17}, {Close: 18}, {Close: 19},
	}

	macd := NewMacd()
	output, err := macd.Run(MacdParameters{
		FastPeriod:   3,
		SlowPeriod:   5,
		SignalPeriod: 3,
		Field:        "close",
	}, candles)
	assert.NoError(t, err)

	// Indices 0..3 of MACD should be 0 (slow period - 1 = 4, so valid from index 4)
	for i := range 4 {
		assert.Equal(t, 0.0, output.Macd[i], "MACD should be 0 at index %d", i)
	}

	// Manually compute fast EMA (period=3) and slow EMA (period=5) for verification
	// Fast EMA: seed = avg(10,11,12)=11, mult=0.5
	// fastEma[2]=11, [3]=12, [4]=13, [5]=14, [6]=15, [7]=16, [8]=17, [9]=18
	// Slow EMA: seed = avg(10,11,12,13,14)=12, mult=2/6=0.3333
	// slowEma[4]=12, [5]=13, [6]=14, [7]=15, [8]=16, [9]=17
	// MACD[4]=13-12=1, [5]=14-13=1, [6]=15-14=1, ...
	for i := 4; i < 10; i++ {
		assert.InDelta(t, 1.0, output.Macd[i], 0.01, "MACD at index %d", i)
	}

	// Signal should be ~1.0 as well (EMA of constant 1.0 = 1.0)
	// Signal starts at index 4 + 3 - 1 = 6
	for i := range 6 {
		assert.Equal(t, 0.0, output.Signal[i], "Signal should be 0 at index %d", i)
	}
	for i := 6; i < 10; i++ {
		assert.InDelta(t, 1.0, output.Signal[i], 0.01, "Signal at index %d", i)
	}

	// Histogram should be ~0 (MACD - Signal ≈ 0)
	for i := 6; i < 10; i++ {
		assert.InDelta(t, 0.0, output.Histogram[i], 0.01, "Histogram at index %d", i)
	}
}

func TestMacd_NonLinearData(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{Close: 10}, {Close: 12}, {Close: 11}, {Close: 15}, {Close: 13},
		{Close: 17}, {Close: 14}, {Close: 18}, {Close: 16}, {Close: 20},
	}

	macd := NewMacd()
	output, err := macd.Run(MacdParameters{
		FastPeriod:   3,
		SlowPeriod:   5,
		SignalPeriod: 3,
		Field:        "close",
	}, candles)
	assert.NoError(t, err)

	// Fast EMA reacts faster than slow EMA, so with generally rising prices
	// MACD should be positive in later indices
	assert.Greater(t, output.Macd[9], 0.0, "MACD should be positive with rising prices")

	// Histogram = MACD - Signal; verify consistency
	signalStart := 5 - 1 + 3 - 1 // = 6
	for i := signalStart; i < 10; i++ {
		assert.InDelta(t, output.Macd[i]-output.Signal[i], output.Histogram[i], 0.0001,
			"Histogram should equal MACD - Signal at index %d", i)
	}
}
