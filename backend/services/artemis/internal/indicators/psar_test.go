package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
)

func TestInitPsarState_Bullish(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 50}, // close[1]=50 >= close[0]=48 → bullish
	}

	sar, ep, af, isLong := initPsarState(candles, 0.02)

	assert.True(t, isLong)
	assert.InDelta(t, 45.0, sar, 0.01)  // low[0]
	assert.InDelta(t, 52.0, ep, 0.01)   // high[1]
	assert.InDelta(t, 0.02, af, 0.001)
}

func TestInitPsarState_Bearish(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 49, Low: 44, Close: 46}, // close[1]=46 < close[0]=48 → bearish
	}

	sar, ep, af, isLong := initPsarState(candles, 0.02)

	assert.False(t, isLong)
	assert.InDelta(t, 50.0, sar, 0.01) // high[0]
	assert.InDelta(t, 44.0, ep, 0.01)  // low[1]
	assert.InDelta(t, 0.02, af, 0.001)
}

func TestUpdateEpAndAf(t *testing.T) {
	t.Parallel()
	// New extreme reached: EP and AF should update
	ep, af := updateEpAndAf(52.0, 0.02, 54.0, 0.02, 0.2)
	assert.InDelta(t, 54.0, ep, 0.01)
	assert.InDelta(t, 0.04, af, 0.001)

	// AF should cap at max
	ep2, af2 := updateEpAndAf(54.0, 0.2, 56.0, 0.02, 0.2)
	assert.InDelta(t, 56.0, ep2, 0.01)
	assert.InDelta(t, 0.2, af2, 0.001)

	// Same extreme: no change
	ep3, af3 := updateEpAndAf(54.0, 0.04, 54.0, 0.02, 0.2)
	assert.InDelta(t, 54.0, ep3, 0.01)
	assert.InDelta(t, 0.04, af3, 0.001)
}

func TestCheckReversal(t *testing.T) {
	t.Parallel()
	// Bullish, low penetrates SAR → reversal
	reversed, newSar := checkReversal(46.0, true, models.CandleStick{High: 50, Low: 44}, 52.0)
	assert.True(t, reversed)
	assert.InDelta(t, 52.0, newSar, 0.01) // EP becomes new SAR

	// Bullish, low above SAR → no reversal
	reversed2, _ := checkReversal(43.0, true, models.CandleStick{High: 50, Low: 44}, 52.0)
	assert.False(t, reversed2)

	// Bearish, high penetrates SAR → reversal
	reversed3, newSar3 := checkReversal(50.0, false, models.CandleStick{High: 52, Low: 46}, 44.0)
	assert.True(t, reversed3)
	assert.InDelta(t, 44.0, newSar3, 0.01)

	// Bearish, high below SAR → no reversal
	reversed4, _ := checkReversal(53.0, false, models.CandleStick{High: 52, Low: 46}, 44.0)
	assert.False(t, reversed4)
}

func TestPsar_Run(t *testing.T) {
	t.Parallel()
	// Uptrending market
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
		{High: 54, Low: 48, Close: 53},
		{High: 56, Low: 50, Close: 55},
		{High: 58, Low: 52, Close: 57},
		{High: 60, Low: 54, Close: 59},
		{High: 62, Low: 56, Close: 61},
	}

	psar := NewPsar()
	output, err := psar.Run(PsarParameters{AfStart: 0.02, AfIncrement: 0.02, AfMax: 0.2}, candles)
	assert.NoError(t, err)
	assert.Len(t, output.Sar, 7)
	assert.Len(t, output.Direction, 7)

	// In uptrend, SAR should be below price (direction = 1)
	for i := 1; i < len(candles); i++ {
		assert.Equal(t, 1.0, output.Direction[i], "Should be bullish at index %d", i)
		assert.Less(t, output.Sar[i], candles[i].Low,
			"SAR should be below low in uptrend at index %d", i)
	}
}

func TestPsar_Run_Downtrend(t *testing.T) {
	t.Parallel()
	// Downtrending market
	candles := []models.CandleStick{
		{High: 62, Low: 56, Close: 58},
		{High: 60, Low: 54, Close: 55},
		{High: 58, Low: 52, Close: 53},
		{High: 56, Low: 50, Close: 51},
		{High: 54, Low: 48, Close: 49},
		{High: 52, Low: 46, Close: 47},
		{High: 50, Low: 44, Close: 45},
	}

	psar := NewPsar()
	output, err := psar.Run(PsarParameters{AfStart: 0.02, AfIncrement: 0.02, AfMax: 0.2}, candles)
	assert.NoError(t, err)

	// In downtrend, SAR should be above price (direction = -1)
	for i := 1; i < len(candles); i++ {
		assert.Equal(t, -1.0, output.Direction[i], "Should be bearish at index %d", i)
		assert.Greater(t, output.Sar[i], candles[i].High,
			"SAR should be above high in downtrend at index %d", i)
	}
}

func TestPsar_Run_Reversal(t *testing.T) {
	t.Parallel()
	// Market that starts up then reverses down
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
		{High: 54, Low: 48, Close: 53},
		{High: 55, Low: 49, Close: 54},
		{High: 53, Low: 42, Close: 43}, // Big drop — should trigger reversal
		{High: 44, Low: 38, Close: 39},
		{High: 40, Low: 34, Close: 35},
	}

	psar := NewPsar()
	output, err := psar.Run(PsarParameters{AfStart: 0.02, AfIncrement: 0.02, AfMax: 0.2}, candles)
	assert.NoError(t, err)

	// Initially bullish
	assert.Equal(t, 1.0, output.Direction[1])

	// Should switch to bearish at some point
	hasBearish := false
	for i := 2; i < len(candles); i++ {
		if output.Direction[i] == -1 {
			hasBearish = true
			break
		}
	}
	assert.True(t, hasBearish, "Should have reversed to bearish")
}

func TestPsar_Run_InsufficientCandles(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
	}

	psar := NewPsar()
	_, err := psar.Run(PsarParameters{AfStart: 0.02, AfIncrement: 0.02, AfMax: 0.2}, candles)
	assert.ErrorIs(t, err, pkg.ErrInsufficientCandles)
}

func TestPsar_Run_DifferentAfParams(t *testing.T) {
	t.Parallel()
	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
		{High: 54, Low: 48, Close: 53},
		{High: 56, Low: 50, Close: 55},
		{High: 58, Low: 52, Close: 57},
	}

	psar := NewPsar()

	// Faster acceleration should make SAR converge faster
	slowOut, _ := psar.Run(PsarParameters{AfStart: 0.01, AfIncrement: 0.01, AfMax: 0.1}, candles)
	fastOut, _ := psar.Run(PsarParameters{AfStart: 0.04, AfIncrement: 0.04, AfMax: 0.4}, candles)

	// With faster AF, SAR should be closer to price (higher in uptrend)
	for i := 2; i < len(candles); i++ {
		assert.GreaterOrEqual(t, fastOut.Sar[i], slowOut.Sar[i],
			"Faster AF should produce higher SAR in uptrend at index %d", i)
	}
}

func TestPsar_Run_HandCalculated(t *testing.T) {
	t.Parallel()
	// Hand calculation for bullish PSAR with af=0.02, inc=0.02, max=0.2
	// Bar 0: H=50 L=45 C=48
	// Bar 1: H=52 L=46 C=51 → bullish start, SAR=45, EP=52, AF=0.02
	// Bar 2: H=55 L=48 C=53
	//   nextSar = 45 + 0.02*(52-45) = 45 + 0.14 = 45.14
	//   clamp: min(45.14, min(low[1]=46, low[0]=45)) = 45 → SAR=45
	//   new high=55 > EP=52 → EP=55, AF=0.04
	// Bar 3: H=57 L=50 C=56
	//   nextSar = 45 + 0.04*(55-45) = 45 + 0.4 = 45.4
	//   clamp: min(45.4, min(low[2]=48, low[1]=46)) = 45.4 → SAR=45.4
	//   new high=57 > EP=55 → EP=57, AF=0.06

	candles := []models.CandleStick{
		{High: 50, Low: 45, Close: 48},
		{High: 52, Low: 46, Close: 51},
		{High: 55, Low: 48, Close: 53},
		{High: 57, Low: 50, Close: 56},
	}

	psar := NewPsar()
	output, err := psar.Run(PsarParameters{AfStart: 0.02, AfIncrement: 0.02, AfMax: 0.2}, candles)
	assert.NoError(t, err)

	assert.InDelta(t, 45.0, output.Sar[1], 0.01)
	assert.InDelta(t, 45.0, output.Sar[2], 0.01)  // clamped to low[0]=45
	assert.InDelta(t, 45.4, output.Sar[3], 0.01)
}
