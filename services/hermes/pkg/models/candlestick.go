package models

import (
	"github.com/shopspring/decimal"
)

type CandleStick struct {
	EventTime int64           `json:"event_time"` // event time
	Broker    string          `json:"broker"`
	Symbol    string          `json:"symbol"`
	Timestamp int64           `json:"timestamp"` // millisecond
	Timeframe string          `json:"timeframe"`
	Open      decimal.Decimal `json:"open"`
	High      decimal.Decimal `json:"high"`
	Low       decimal.Decimal `json:"low"`
	Close     decimal.Decimal `json:"close"`
	Volume    decimal.Decimal `json:"volume"`
}
