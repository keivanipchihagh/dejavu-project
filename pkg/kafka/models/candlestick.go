package models

type CandleStick struct {
	Broker string  `json:"broker"`
	Symbol string  `json:"symbol"`
	Time   int64   `json:"time"` // ms
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}
