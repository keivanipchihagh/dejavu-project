package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestAtr_Run(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 48.70, Low: 47.79, Close: 48.16},
		{High: 48.72, Low: 48.14, Close: 48.61},
		{High: 48.90, Low: 48.39, Close: 48.75},
		{High: 48.87, Low: 48.37, Close: 48.63},
		{High: 48.82, Low: 48.24, Close: 48.74},
		{High: 49.05, Low: 48.64, Close: 49.03},
		{High: 49.20, Low: 48.94, Close: 49.07},
		{High: 49.35, Low: 48.86, Close: 49.32},
		{High: 49.92, Low: 49.50, Close: 49.91},
		{High: 50.19, Low: 49.87, Close: 50.13},
		{High: 50.12, Low: 49.20, Close: 49.53},
	}

	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		expectedErr error
	}{
		{
			name:    "period 5 with 11 candles",
			candles: candles,
			period:  5,
		},
		{
			name:        "insufficient candles",
			candles:     candles[:3],
			period:      5,
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			atr := NewAtr()
			output, err := atr.Run(AtrParameters{Period: test.period}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.Atr, len(test.candles))

			// Indices 0..period should have specific behavior: 0..period-1 are 0
			for i := 0; i < test.period; i++ {
				assert.Equal(t, 0.0, output.Atr[i], "ATR should be 0 at index %d", i)
			}
			// ATR values should be positive
			for i := test.period; i < len(test.candles); i++ {
				assert.Greater(t, output.Atr[i], 0.0, "ATR should be positive at index %d", i)
			}
		})
	}
}

func TestAtr_Values(t *testing.T) {
	t.Parallel()
	// Constant range candles: high-low=2, close=prev close, so TR=2 always
	candles := make([]models.CandleStick, 10)
	for i := range candles {
		candles[i] = models.CandleStick{High: 51, Low: 49, Close: 50}
	}

	atr := NewAtr()
	output, err := atr.Run(AtrParameters{Period: 3}, candles)
	assert.NoError(t, err)

	// TR is always 2, so ATR should converge to 2
	for i := 3; i < 10; i++ {
		assert.InDelta(t, 2.0, output.Atr[i], 0.01, "ATR at index %d", i)
	}
}
