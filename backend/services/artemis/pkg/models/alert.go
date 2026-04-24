package models

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type Alert struct {
	Id         uuid.UUID       `json:"id"`
	StrategyId string          `json:"strategy_id"`
	Broker     string          `json:"broker"`
	Symbol     string          `json:"symbol"`
	Interval   string          `json:"interval"`
	Parameters json.RawMessage `json:"parameters"`
	Active     bool            `json:"active"`
}

func (a Alert) String() string {
	return fmt.Sprintf(
		"Alert{Id: %s, StrategyId: %s, Broker: %s, Symbol: %s, Interval: %s, Active: %t}",
		a.Id, a.StrategyId, a.Broker, a.Symbol, a.Interval, a.Active,
	)
}
