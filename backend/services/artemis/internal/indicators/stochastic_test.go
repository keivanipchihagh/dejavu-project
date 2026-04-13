package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestStochastic_Run(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 51, Low: 46, Close: 49},
		{High: 52, Low: 47, Close: 50},
		{High: 53, Low: 48, Close: 51},
		{High: 54, Low: 49, Close: 52},
		{High: 55, Low: 50, Close: 53},
		{High: 54, Low: 49, Close: 51},
		{High: 53, Low: 48, Close: 50},
		{High: 52, Low: 47, Close: 49},
		{High: 51, Low: 46, Close: 48},
	}

	tests := []struct {
		name        string
		candles     []models.CandleStick
		kPeriod     int
		dPeriod     int
		expectedErr error
	}{
		{
			name:    "k=5 d=3",
			candles: candles,
			kPeriod: 5,
			dPeriod: 3,
		},
		{
			name:        "insufficient candles",
			candles:     candles[:3],
			kPeriod:     5,
			dPeriod:     3,
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			stoch := NewStochastic()
			output, err := stoch.Run(StochasticParameters{
				KPeriod: test.kPeriod,
				DPeriod: test.dPeriod,
			}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.K, len(test.candles))
			assert.Len(t, output.D, len(test.candles))

			// %K should be 0-100
			for i := test.kPeriod - 1; i < len(test.candles); i++ {
				assert.GreaterOrEqual(t, output.K[i], 0.0, "K at index %d", i)
				assert.LessOrEqual(t, output.K[i], 100.0, "K at index %d", i)
			}
			// %D should be 0-100
			dStart := test.kPeriod - 1 + test.dPeriod - 1
			for i := dStart; i < len(test.candles); i++ {
				assert.GreaterOrEqual(t, output.D[i], 0.0, "D at index %d", i)
				assert.LessOrEqual(t, output.D[i], 100.0, "D at index %d", i)
			}
		})
	}
}

func TestStochastic_Values(t *testing.T) {
	t.Parallel()
	// Simple case: close at highest high => K=100
	candles := []models.CandleStick{
		{High: 50, Low: 40, Close: 45},
		{High: 50, Low: 40, Close: 45},
		{High: 50, Low: 40, Close: 50}, // close = highest high
	}

	stoch := NewStochastic()
	output, err := stoch.Run(StochasticParameters{KPeriod: 3, DPeriod: 2}, candles)
	assert.NoError(t, err)
	assert.InDelta(t, 100.0, output.K[2], 0.01)
}

func TestStochastic_CloseAtLow(t *testing.T) {
	t.Parallel()
	// Close at lowest low => K=0
	candles := []models.CandleStick{
		{High: 50, Low: 40, Close: 45},
		{High: 50, Low: 40, Close: 45},
		{High: 50, Low: 40, Close: 40}, // close = lowest low
	}

	stoch := NewStochastic()
	output, err := stoch.Run(StochasticParameters{KPeriod: 3, DPeriod: 2}, candles)
	assert.NoError(t, err)
	assert.InDelta(t, 0.0, output.K[2], 0.01)
}
