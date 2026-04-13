package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestBbands_Run(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{Close: 10}, {Close: 11}, {Close: 12}, {Close: 13}, {Close: 14},
		{Close: 15}, {Close: 16}, {Close: 17}, {Close: 18}, {Close: 19},
	}

	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		stdDevMul   float64
		expectedErr error
	}{
		{
			name:      "period 5 mul 2",
			candles:   candles,
			period:    5,
			stdDevMul: 2.0,
		},
		{
			name:        "insufficient candles",
			candles:     candles[:3],
			period:      5,
			stdDevMul:   2.0,
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			bb := NewBbands()
			output, err := bb.Run(BbandsParameters{
				Period:    test.period,
				StdDevMul: test.stdDevMul,
				Field:     "close",
			}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.Upper, len(test.candles))
			assert.Len(t, output.Middle, len(test.candles))
			assert.Len(t, output.Lower, len(test.candles))

			// Upper >= Middle >= Lower
			for i := test.period - 1; i < len(test.candles); i++ {
				assert.GreaterOrEqual(t, output.Upper[i], output.Middle[i], "at index %d", i)
				assert.GreaterOrEqual(t, output.Middle[i], output.Lower[i], "at index %d", i)
			}
		})
	}
}

func TestBbands_ConstantPrice(t *testing.T) {
	t.Parallel()
	// All same price: stddev=0, so upper=middle=lower=price
	candles := make([]models.CandleStick, 10)
	for i := range candles {
		candles[i] = models.CandleStick{Close: 50}
	}

	bb := NewBbands()
	output, err := bb.Run(BbandsParameters{Period: 5, StdDevMul: 2.0, Field: "close"}, candles)
	assert.NoError(t, err)

	for i := 4; i < 10; i++ {
		assert.Equal(t, 50.0, output.Upper[i])
		assert.Equal(t, 50.0, output.Middle[i])
		assert.Equal(t, 50.0, output.Lower[i])
	}
}

func TestBbands_Symmetry(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{Close: 10}, {Close: 12}, {Close: 11}, {Close: 13}, {Close: 14},
		{Close: 12}, {Close: 15}, {Close: 11}, {Close: 13}, {Close: 14},
	}

	bb := NewBbands()
	output, err := bb.Run(BbandsParameters{Period: 5, StdDevMul: 2.0, Field: "close"}, candles)
	assert.NoError(t, err)

	// Upper and Lower should be symmetric around Middle
	for i := 4; i < 10; i++ {
		assert.InDelta(t, output.Middle[i], (output.Upper[i]+output.Lower[i])/2, 0.0001, "at index %d", i)
	}
}
