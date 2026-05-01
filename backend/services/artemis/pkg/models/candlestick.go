package models

import (
	"fmt"
	"time"
)

// CandleStick is the unified candle shape used across services. The
// (BrokerId, MarketId, TimeframeId, Timestamp) tuple uniquely identifies
// a row.
type CandleStick struct {
	// BrokerId identifies the source exchange.
	BrokerId int32 `json:"broker_id"`

	// MarketId identifies the trading pair (e.g. BTC/USDT) on that broker.
	MarketId int32 `json:"market_id"`

	// TimeframeId identifies the candle resolution (e.g. 1m, 1h, 1d).
	TimeframeId int32 `json:"timeframe_id"`

	// Timestamp is the opening time of the candle (ms since epoch).
	Timestamp time.Time `json:"timestamp"`

	// Open / High / Low / Close prices for the period.
	Open  float64 `json:"open"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
	Close float64 `json:"close"`

	// Volume is the total traded base-asset volume during the period.
	Volume float64 `json:"volume"`
}

func (cs CandleStick) String() string {
	return fmt.Sprintf(
		"CandleStick{Timestamp: %s, MarketId: %d, BrokerId: %d, TimeframeId: %d}",
		cs.Timestamp, cs.MarketId, cs.BrokerId, cs.TimeframeId,
	)
}
