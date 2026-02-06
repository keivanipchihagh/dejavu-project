package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Optimization struct {
	Id        uuid.UUID  `json:"id"`
	Strategy  Strategy   `json:"strategy"`
	Backtests []Backtest `json:"backtests"`
	CreatedAt time.Time  `json:"created_at"`
}

func (i Optimization) String() string {
	return fmt.Sprintf("Optimization{Id: %s, Strategy: %s}", i.Id, i.Strategy)
}
