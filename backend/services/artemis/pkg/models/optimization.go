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
	CreatedAt           time.Time           `json:"created_at"`
}

func (o Optimization) String() string {
	return fmt.Sprintf("Optimization{Id: %d, Strategy: %s, CreatedAt: %v}", o.Id, o.Strategy, o.CreatedAt)
}
