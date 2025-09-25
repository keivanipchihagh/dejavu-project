package models

import (
	"time"

	"github.com/google/uuid"
)

type Optimization struct {
	Id        uuid.UUID  `json:"id"`
	Strategy  Strategy   `json:"strategy"`
	Backtests []Backtest `json:"backtests"`
	CreatedAt time.Time  `json:"created_at"`
}
