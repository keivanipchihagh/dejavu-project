package walkforward

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ----- schedule -----

func TestSchedule_RollingProducesContiguousSlidingWindows(t *testing.T) {
	// 100-second range, IS=20, OOS=10, step=10, rolling.
	// Segment 0: IS [0,20)  OOS [20,30)
	// Segment 1: IS [10,30) OOS [30,40)
	// ...
	// Last segment whose OOS fits: IS [70,90) OOS [90,100)
	// → 8 segments total.
	segs, err := buildSchedule(0, 100, models.WalkForwardConfig{
		IsWindowSeconds: 20, OosWindowSeconds: 10, StepSeconds: 10,
		Mode: models.WalkForwardModeRolling,
	})
	require.NoError(t, err)
	require.Len(t, segs, 8)

	// First IS is anchored at 0; IS size is constant across segments.
	for i, s := range segs {
		assert.Equalf(t, int64(20), s.isTo-s.isFrom, "segment %d IS size", i)
		assert.Equalf(t, int64(10), s.oosTo-s.oosFrom, "segment %d OOS size", i)
		assert.Equalf(t, s.isTo, s.oosFrom, "OOS must start where IS ends (segment %d)", i)
	}
	// Sliding by step_seconds means IS start advances each step.
	assert.Equal(t, int64(0), segs[0].isFrom)
	assert.Equal(t, int64(10), segs[1].isFrom)
}

func TestSchedule_AnchoredGrowsISWindow(t *testing.T) {
	segs, err := buildSchedule(0, 100, models.WalkForwardConfig{
		IsWindowSeconds: 20, OosWindowSeconds: 10, StepSeconds: 10,
		Mode: models.WalkForwardModeAnchored,
	})
	require.NoError(t, err)
	require.NotEmpty(t, segs)

	// Anchored: IS always starts at the range start, and IS_to grows.
	for i, s := range segs {
		assert.Equalf(t, int64(0), s.isFrom, "anchored IS must start at the range start (segment %d)", i)
	}
	assert.Less(t, segs[0].isTo, segs[len(segs)-1].isTo, "IS window must grow across segments")
}

func TestSchedule_RangeTooShortReturnsNoSegments(t *testing.T) {
	// IS+OOS larger than the range.
	_, err := buildSchedule(0, 25, models.WalkForwardConfig{
		IsWindowSeconds: 20, OosWindowSeconds: 10, StepSeconds: 5,
		Mode: models.WalkForwardModeRolling,
	})
	assert.ErrorIs(t, err, pkg.ErrWalkForwardNoSegments)
}

func TestSchedule_BadConfigReturnsInvalid(t *testing.T) {
	cases := []models.WalkForwardConfig{
		{IsWindowSeconds: 0, OosWindowSeconds: 10, StepSeconds: 1, Mode: models.WalkForwardModeRolling},
		{IsWindowSeconds: 10, OosWindowSeconds: 0, StepSeconds: 1, Mode: models.WalkForwardModeRolling},
		{IsWindowSeconds: 10, OosWindowSeconds: 10, StepSeconds: 0, Mode: models.WalkForwardModeRolling},
		{IsWindowSeconds: -1, OosWindowSeconds: 10, StepSeconds: 1, Mode: models.WalkForwardModeRolling},
		{IsWindowSeconds: 10, OosWindowSeconds: 10, StepSeconds: 1, Mode: ""},
		{IsWindowSeconds: 10, OosWindowSeconds: 10, StepSeconds: 1, Mode: "bogus"},
	}
	for i, c := range cases {
		_, err := buildSchedule(0, 100, c)
		assert.ErrorIsf(t, err, pkg.ErrWalkForwardInvalidConfig, "case %d %+v", i, c)
	}
}

// ----- sliceCandles -----

func TestSliceCandles_HalfOpenInterval(t *testing.T) {
	// Build 10 candles at t=0..9 seconds.
	candles := make([]models.CandleStick, 10)
	for i := range candles {
		candles[i] = models.CandleStick{Timestamp: time.Unix(int64(i), 0).UTC()}
	}

	got := sliceCandles(candles, 3, 7) // [3, 7) → indexes 3, 4, 5, 6
	require.Len(t, got, 4)
	assert.Equal(t, int64(3), got[0].Timestamp.Unix())
	assert.Equal(t, int64(6), got[3].Timestamp.Unix())
}

func TestSliceCandles_EmptyWhenRangeOutside(t *testing.T) {
	candles := make([]models.CandleStick, 5)
	for i := range candles {
		candles[i] = models.CandleStick{Timestamp: time.Unix(int64(i), 0).UTC()}
	}
	assert.Empty(t, sliceCandles(candles, 100, 200))
}
