package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestCci_Run(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 25.0, Low: 23.0, Close: 24.0},
		{High: 26.0, Low: 24.0, Close: 25.0},
		{High: 27.0, Low: 25.0, Close: 26.0},
		{High: 26.0, Low: 24.0, Close: 25.0},
		{High: 25.0, Low: 23.0, Close: 24.0},
		{High: 28.0, Low: 26.0, Close: 27.0},
		{High: 29.0, Low: 27.0, Close: 28.0},
		{High: 27.0, Low: 25.0, Close: 26.0},
		{High: 26.0, Low: 24.0, Close: 25.0},
		{High: 28.0, Low: 26.0, Close: 27.0},
	}

	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		expectedErr error
	}{
		{
			name:    "period 5",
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
			cci := NewCci()
			output, err := cci.Run(CciParameters{Period: test.period}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.Cci, len(test.candles))

			// Indices before period-1 should be 0
			for i := 0; i < test.period-1; i++ {
				assert.Equal(t, 0.0, output.Cci[i], "CCI should be 0 at index %d", i)
			}
		})
	}
}

func TestCci_ConstantPrice(t *testing.T) {
	t.Parallel()
	// Constant TP => mean deviation = 0 => CCI = 0
	candles := make([]models.CandleStick, 10)
	for i := range candles {
		candles[i] = models.CandleStick{High: 50, Low: 50, Close: 50}
	}

	cci := NewCci()
	output, err := cci.Run(CciParameters{Period: 5}, candles)
	assert.NoError(t, err)

	for i := 4; i < 10; i++ {
		assert.Equal(t, 0.0, output.Cci[i], "CCI should be 0 with constant price at index %d", i)
	}
}

func TestCci_RisingPrices(t *testing.T) {
	t.Parallel()
	// Steadily rising prices => latest TP > mean => CCI should be positive
	candles := make([]models.CandleStick, 10)
	for i := range candles {
		v := float64(10 + i)
		candles[i] = models.CandleStick{High: v + 1, Low: v - 1, Close: v}
	}

	cci := NewCci()
	output, err := cci.Run(CciParameters{Period: 5}, candles)
	assert.NoError(t, err)

	// CCI should be positive for rising trend (latest TP above SMA of TP)
	for i := 4; i < 10; i++ {
		assert.Greater(t, output.Cci[i], 0.0, "CCI should be positive at index %d", i)
	}
}
