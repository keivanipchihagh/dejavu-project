package models

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type Alert struct {
	Id         uuid.UUID       `json:"id"`
	StrategyId string          `json:"strategy_id"`
	BrokerId   int32           `json:"broker_id"`
	SymbolId   int32           `json:"symbol_id"`
	IntervalId string          `json:"interval_id"`
	Parameters json.RawMessage `json:"parameters"`
	Active     bool            `json:"active"`
}

func (a Alert) String() string {
	return fmt.Sprintf(
		"Alert{Id: %s, StrategyId: %s, BrokerId: %d, SymbolId: %d, IntervalId: %s, Active: %t}",
		a.Id, a.StrategyId, a.BrokerId, a.SymbolId, a.IntervalId, a.Active,
	)
}
