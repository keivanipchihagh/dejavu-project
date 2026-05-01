package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Optimization struct {
	Id        uuid.UUID  `json:"id"`
	UserId    int32      `json:"user_id"`
	Strategy  Strategy   `json:"strategy"`
	Backtests []Backtest `json:"backtests"`
	CreatedAt time.Time  `json:"created_at"`
}

func (o Optimization) String() string {
	return fmt.Sprintf("Optimization{Id: %s, Strategy: %s, CreatedAt: %v}", o.Id, o.Strategy, o.CreatedAt)
}
