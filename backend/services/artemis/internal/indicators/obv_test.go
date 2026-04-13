package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestCompareClose(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 1, compareClose(11, 10))
	assert.Equal(t, -1, compareClose(9, 10))
	assert.Equal(t, 0, compareClose(10, 10))
}

func TestCalcObvStep(t *testing.T) {
	t.Parallel()
	// Up day: add volume
	assert.InDelta(t, 300.0, calcObvStep(100, 1, 200), 0.01)
	// Down day: subtract volume
	assert.InDelta(t, -100.0, calcObvStep(100, -1, 200), 0.01)
	// Flat day: no change
	assert.InDelta(t, 100.0, calcObvStep(100, 0, 200), 0.01)
}

func TestObv_Run(t *testing.T) {
	t.Parallel()
	// Hand-calculated:
	// OBV[0] = 0
	// OBV[1] = 0 + 200 = 200    (close 11 > 10, up)
	// OBV[2] = 200 - 150 = 50   (close 10.5 < 11, down)
	// OBV[3] = 50 + 300 = 350   (close 12 > 10.5, up)
	// OBV[4] = 350 - 250 = 100  (close 11.5 < 12, down)
	candles := []models.CandleStick{
		{Close: 10, Volume: 100},
		{Close: 11, Volume: 200},
		{Close: 10.5, Volume: 150},
		{Close: 12, Volume: 300},
		{Close: 11.5, Volume: 250},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)
	assert.Len(t, output.Obv, 5)

	assert.InDelta(t, 0.0, output.Obv[0], 0.01)
	assert.InDelta(t, 200.0, output.Obv[1], 0.01)
	assert.InDelta(t, 50.0, output.Obv[2], 0.01)
	assert.InDelta(t, 350.0, output.Obv[3], 0.01)
	assert.InDelta(t, 100.0, output.Obv[4], 0.01)
}

func TestObv_Run_AllUp(t *testing.T) {
	t.Parallel()
	// All up closes: OBV should be cumulative sum of volumes
	// OBV[0]=0, OBV[1]=100, OBV[2]=200, OBV[3]=300
	candles := []models.CandleStick{
		{Close: 10, Volume: 100},
		{Close: 11, Volume: 100},
		{Close: 12, Volume: 100},
		{Close: 13, Volume: 100},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)

	assert.InDelta(t, 0.0, output.Obv[0], 0.01)
	assert.InDelta(t, 100.0, output.Obv[1], 0.01)
	assert.InDelta(t, 200.0, output.Obv[2], 0.01)
	assert.InDelta(t, 300.0, output.Obv[3], 0.01)
}

func TestObv_Run_AllDown(t *testing.T) {
	t.Parallel()
	// All down closes: OBV should be negative cumulative sum of volumes
	// OBV[0]=0, OBV[1]=-100, OBV[2]=-200, OBV[3]=-300
	candles := []models.CandleStick{
		{Close: 13, Volume: 100},
		{Close: 12, Volume: 100},
		{Close: 11, Volume: 100},
		{Close: 10, Volume: 100},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)

	assert.InDelta(t, 0.0, output.Obv[0], 0.01)
	assert.InDelta(t, -100.0, output.Obv[1], 0.01)
	assert.InDelta(t, -200.0, output.Obv[2], 0.01)
	assert.InDelta(t, -300.0, output.Obv[3], 0.01)
}

func TestObv_Run_FlatCloses(t *testing.T) {
	t.Parallel()
	// All equal closes: OBV should stay at 0
	candles := []models.CandleStick{
		{Close: 50, Volume: 1000},
		{Close: 50, Volume: 2000},
		{Close: 50, Volume: 3000},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)

	for i := range output.Obv {
		assert.InDelta(t, 0.0, output.Obv[i], 0.01, "OBV should be 0 at index %d for flat closes", i)
	}
}

func TestObv_Run_InsufficientCandles(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{Close: 10, Volume: 100},
	}

	obv := NewObv()
	_, err := obv.Run(ObvParameters{}, candles)
	assert.ErrorIs(t, err, pkg.ErrInsufficientCandles)
}

func TestObv_Run_ZeroVolume(t *testing.T) {
	t.Parallel()
	// Zero volume should not change OBV
	candles := []models.CandleStick{
		{Close: 10, Volume: 0},
		{Close: 11, Volume: 0},
		{Close: 12, Volume: 0},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)

	for i := range output.Obv {
		assert.InDelta(t, 0.0, output.Obv[i], 0.01)
	}
}

func TestObv_Run_LargeVolumes(t *testing.T) {
	t.Parallel()
	// Verify accumulation with large volumes
	// OBV[0]=0, OBV[1]=1_000_000, OBV[2]=1_000_000-500_000=500_000
	candles := []models.CandleStick{
		{Close: 100, Volume: 500000},
		{Close: 110, Volume: 1000000},
		{Close: 105, Volume: 500000},
	}

	obv := NewObv()
	output, err := obv.Run(ObvParameters{}, candles)
	assert.NoError(t, err)

	assert.InDelta(t, 0.0, output.Obv[0], 0.01)
	assert.InDelta(t, 1000000.0, output.Obv[1], 0.01)
	assert.InDelta(t, 500000.0, output.Obv[2], 0.01)
}
