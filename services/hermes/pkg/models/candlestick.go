package models

type CandleStick struct {
	EventTime int64   `json:"event_time"` // event time
	Broker    string  `json:"broker"`
	Symbol    string  `json:"symbol"`
	Timestamp int64   `json:"timestamp"` // millisecond
	Timeframe string  `json:"timeframe"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}
