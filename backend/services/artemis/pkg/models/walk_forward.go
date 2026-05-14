package models

import "time"

// WalkForwardMode chooses how the in-sample window evolves across
// segments. Strings rather than ints so JSONB rows stay readable.
type WalkForwardMode string

const (
	WalkForwardModeRolling  WalkForwardMode = "rolling"
	WalkForwardModeAnchored WalkForwardMode = "anchored"
)

// WalkForwardConfig is the user-supplied schedule for the analysis.
// All three durations are seconds, validated by the handler before
// any work happens.
type WalkForwardConfig struct {
	IsWindowSeconds  int64           `json:"is_window_seconds"`
	OosWindowSeconds int64           `json:"oos_window_seconds"`
	StepSeconds      int64           `json:"step_seconds"`
	Mode             WalkForwardMode `json:"mode"`
}

// WalkForwardSegment captures one IS-then-OOS pair: an optimization
// fit on the IS slice (the winner's params get applied to OOS), and
// a single backtest that ran the winner against the OOS slice.
type WalkForwardSegment struct {
	IsFrom  int64 `json:"is_from"`
	IsTo    int64 `json:"is_to"`
	OosFrom int64 `json:"oos_from"`
	OosTo   int64 `json:"oos_to"`

	// Full IS optimization is preserved (per design decision) so the UI
	// can replay any segment's grid in detail. Yes, this is heavy. Yes,
	// it bloats the row. The alternative — summary only — locks future
	// drill-down behind a re-run.
	InSampleOptimization Optimization `json:"in_sample_optimization"`

	// The backtest produced by applying the IS winner's params to the
	// OOS slice. Chained across segments, the OOS equity curves form
	// the walk-forward result.
	OutOfSampleBacktest Backtest `json:"out_of_sample_backtest"`
}

// WalkForward is the persisted top-level record.
type WalkForward struct {
	Id                  int32                `json:"id"`
	UserId              int32                `json:"user_id"`
	Strategy            Strategy             `json:"strategy"`
	CandlestickSelector CandlestickSelector  `json:"candlestick_selector"`
	Config              WalkForwardConfig    `json:"config"`
	SampleRate          float64              `json:"sample_rate"`
	Segments            []WalkForwardSegment `json:"segments"`
	CreatedAt           time.Time            `json:"created_at"`
}
