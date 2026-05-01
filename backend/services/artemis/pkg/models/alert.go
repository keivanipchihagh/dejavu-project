package models

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

type Alert struct {
	Id          uuid.UUID       `json:"id"`
	UserId      int32           `json:"user_id"`
	StrategyId  string          `json:"strategy_id"`
	BrokerId    int32           `json:"broker_id"`
	MarketId    int32           `json:"market_id"`
	TimeframeId int32           `json:"timeframe_id"`
	Parameters  json.RawMessage `json:"parameters"`
	Active      bool            `json:"active"`
}

func (a Alert) String() string {
	return fmt.Sprintf(
		"Alert{Id: %s, StrategyId: %s, BrokerId: %d, MarketId: %d, TimeframeId: %d, Active: %t}",
		a.Id, a.StrategyId, a.BrokerId, a.MarketId, a.TimeframeId, a.Active,
	)
}
