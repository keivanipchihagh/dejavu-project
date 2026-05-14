package models

import (
	"fmt"
	"time"
)

type Optimization struct {
	Id                  int32               `json:"id"`
	UserId              int32               `json:"user_id"`
	Strategy            Strategy            `json:"strategy"`
	Backtests           []Backtest          `json:"backtests"`
	CandlestickSelector CandlestickSelector `json:"candlestick_selector"`
	// SampleRate is the fraction of the full parameter grid that was
	// evaluated, in (0, 1]. 1.0 means the full grid; lower values mean
	// a random subset.
	SampleRate float64   `json:"sample_rate"`
	CreatedAt  time.Time `json:"created_at"`
}

func (o Optimization) String() string {
	return fmt.Sprintf("Optimization{Id: %d, Strategy: %s, CreatedAt: %v}", o.Id, o.Strategy, o.CreatedAt)
}
