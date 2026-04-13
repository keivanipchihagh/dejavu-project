package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestCalcDirectionalMovement(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45},
		{High: 52, Low: 46}, // upMove=2, downMove=-1 → +DM=2, -DM=0
		{High: 51, Low: 44}, // upMove=-1, downMove=2 → +DM=0, -DM=2
		{High: 53, Low: 43}, // upMove=2, downMove=1 → +DM=2 (up>down), -DM=0
		{High: 53, Low: 43}, // upMove=0, downMove=0 → +DM=0, -DM=0
	}

	plusDM, minusDM := calcDirectionalMovement(candles)

	assert.Len(t, plusDM, 5)
	assert.Len(t, minusDM, 5)

	// Index 0 undefined
	assert.Equal(t, 0.0, plusDM[0])
	assert.Equal(t, 0.0, minusDM[0])

	// Index 1: upMove=2 > downMove=-1, upMove>0 → +DM=2
	assert.InDelta(t, 2.0, plusDM[1], 0.01)
	assert.InDelta(t, 0.0, minusDM[1], 0.01)

	// Index 2: downMove=2 > upMove=-1, downMove>0 → -DM=2
	assert.InDelta(t, 0.0, plusDM[2], 0.01)
	assert.InDelta(t, 2.0, minusDM[2], 0.01)

	// Index 3: upMove=2 > downMove=1, upMove>0 → +DM=2
	assert.InDelta(t, 2.0, plusDM[3], 0.01)
	assert.InDelta(t, 0.0, minusDM[3], 0.01)

	// Index 4: both 0
	assert.InDelta(t, 0.0, plusDM[4], 0.01)
	assert.InDelta(t, 0.0, minusDM[4], 0.01)
}

func TestCalcTrueRange(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51}, // TR = max(6, |52-48|=4, |46-48|=2) = 6
		{High: 53, Low: 44, Close: 45}, // TR = max(9, |53-51|=2, |44-51|=7) = 9
		{High: 47, Low: 43, Close: 46}, // TR = max(4, |47-45|=2, |43-45|=2) = 4
	}

	tr := calcTrueRange(candles)

	assert.Len(t, tr, 4)
	assert.Equal(t, 0.0, tr[0])
	assert.InDelta(t, 6.0, tr[1], 0.01)
	assert.InDelta(t, 9.0, tr[2], 0.01)
	assert.InDelta(t, 4.0, tr[3], 0.01)
}

func TestWilderSmooth(t *testing.T) {
	t.Parallel()
	// Simple values: indices 1..3 = {6, 9, 4}, period=3
	// Seed = sum(6+9+4) = 19, smoothed[3] = 19
	// smoothed[4] = 19 - 19/3 + 5 = 19 - 6.333 + 5 = 17.667
	values := []float64{0, 6, 9, 4, 5}
	result := wilderSmooth(values, 3)

	assert.Len(t, result, 5)
	assert.Equal(t, 0.0, result[0])
	assert.Equal(t, 0.0, result[1])
	assert.Equal(t, 0.0, result[2])
	assert.InDelta(t, 19.0, result[3], 0.01)
	assert.InDelta(t, 17.667, result[4], 0.01)
}

func TestCalcDI(t *testing.T) {
	t.Parallel()
	smoothedDM := []float64{0, 0, 0, 10}
	smoothedTR := []float64{0, 0, 0, 20}

	di := calcDI(smoothedDM, smoothedTR)

	assert.InDelta(t, 50.0, di[3], 0.01) // 10/20 * 100
	assert.Equal(t, 0.0, di[0])
}

func TestCalcDI_ZeroTR(t *testing.T) {
	t.Parallel()
	smoothedDM := []float64{5}
	smoothedTR := []float64{0}

	di := calcDI(smoothedDM, smoothedTR)
	assert.Equal(t, 0.0, di[0])
}

func TestCalcDX(t *testing.T) {
	t.Parallel()
	plusDI := []float64{30.0}
	minusDI := []float64{10.0}

	dx := calcDX(plusDI, minusDI)

	// |30-10| / (30+10) * 100 = 20/40 * 100 = 50
	assert.InDelta(t, 50.0, dx[0], 0.01)
}

func TestCalcDX_ZeroSum(t *testing.T) {
	t.Parallel()
	plusDI := []float64{0.0}
	minusDI := []float64{0.0}

	dx := calcDX(plusDI, minusDI)
	assert.Equal(t, 0.0, dx[0])
}

func TestAdx_Run(t *testing.T) {
	t.Parallel()
	// Trending upward market for ADX calculation
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
		{High: 54, Low: 48, Close: 53},
		{High: 56, Low: 50, Close: 55},
		{High: 58, Low: 52, Close: 57},
		{High: 60, Low: 54, Close: 59},
		{High: 62, Low: 56, Close: 61},
		{High: 64, Low: 58, Close: 63},
		{High: 66, Low: 60, Close: 65},
		{High: 68, Low: 62, Close: 67},
		{High: 70, Low: 64, Close: 69},
	}

	tests := []struct {
		name        string
		candles     []models.CandleStick
		period      int
		expectedErr error
	}{
		{
			name:    "period 3 with 11 candles",
			candles: candles,
			period:  3,
		},
		{
			name:        "insufficient candles",
			candles:     candles[:5],
			period:      3,
			expectedErr: pkg.ErrInsufficientCandles,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			adx := NewAdx()
			output, err := adx.Run(AdxParameters{Period: test.period}, test.candles)
			if test.expectedErr != nil {
				assert.ErrorIs(t, err, test.expectedErr)
				return
			}
			assert.NoError(t, err)
			assert.Len(t, output.Adx, len(test.candles))
			assert.Len(t, output.PlusDI, len(test.candles))
			assert.Len(t, output.MinusDI, len(test.candles))

			// ADX indices before 2*period should be 0
			for i := 0; i < 2*test.period; i++ {
				assert.Equal(t, 0.0, output.Adx[i], "ADX should be 0 at index %d", i)
			}

			// ADX should be positive from 2*period onward
			for i := 2 * test.period; i < len(test.candles); i++ {
				assert.GreaterOrEqual(t, output.Adx[i], 0.0, "ADX should be >= 0 at index %d", i)
			}
		})
	}
}

func TestAdx_TrendingMarket(t *testing.T) {
	t.Parallel()
	// Strong consistent uptrend: +DI should dominate -DI
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 53, Low: 47, Close: 52},
		{High: 56, Low: 50, Close: 55},
		{High: 59, Low: 53, Close: 58},
		{High: 62, Low: 56, Close: 61},
		{High: 65, Low: 59, Close: 64},
		{High: 68, Low: 62, Close: 67},
		{High: 71, Low: 65, Close: 70},
	}

	adx := NewAdx()
	output, err := adx.Run(AdxParameters{Period: 3}, candles)
	assert.NoError(t, err)

	// In a strong uptrend, +DI should be greater than -DI after the warmup
	for i := 3; i < len(candles); i++ {
		assert.Greater(t, output.PlusDI[i], output.MinusDI[i],
			"+DI should be > -DI in uptrend at index %d", i)
	}

	// ADX should indicate a trend (> 0)
	for i := 6; i < len(candles); i++ {
		assert.Greater(t, output.Adx[i], 0.0, "ADX should indicate trend at index %d", i)
	}
}

func TestAdx_RangeboundMarket(t *testing.T) {
	t.Parallel()
	// Oscillating market: high and low alternate, no consistent direction
	candles := []models.CandleStick{
		{High: 52, Low: 48, Close: 50},
		{High: 53, Low: 47, Close: 51},
		{High: 52, Low: 48, Close: 49},
		{High: 53, Low: 47, Close: 51},
		{High: 52, Low: 48, Close: 49},
		{High: 53, Low: 47, Close: 51},
		{High: 52, Low: 48, Close: 49},
		{High: 53, Low: 47, Close: 51},
	}

	adx := NewAdx()
	output, err := adx.Run(AdxParameters{Period: 3}, candles)
	assert.NoError(t, err)

	// In a ranging market, ADX should be lower than in a trending market
	for i := 6; i < len(candles); i++ {
		assert.Less(t, output.Adx[i], 50.0,
			"ADX should be moderate/low in ranging market at index %d", i)
	}
}
