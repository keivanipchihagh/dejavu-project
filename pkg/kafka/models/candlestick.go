package models

import "encoding/json"

type CandleStick struct {
	EventTime int64   `json:"event_time"` // event time
	Broker    string  `json:"broker"`
	Symbol    string  `json:"symbol"`
	Timestamp int64   `json:"timestamp"` // ms
	Timeframe string  `json:"timeframe"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}

// Merge merges two CandleStick objects into one, updating the fields based on the EventTime.
//
// The new CandleStick object is merged into the old one, updating the Open, Close, High, Low, and Volume fields.
// The function panics if the Broker, Symbol, Timeframe, or Timestamp fields do not match between the two objects.
// Returns the merged CandleStick object.
func (old CandleStick) Merge(new CandleStick) CandleStick {
	// Sanity check
	if old.Broker != new.Broker || old.Symbol != new.Symbol || old.Timeframe != new.Timeframe || old.Timestamp != new.Timestamp {
		panic("mismatched candlesticks")
	}

	if new.EventTime < old.EventTime {
		old.Open = new.Open // earliest open
	}
	if new.EventTime > old.EventTime {
		old.Close = new.Close // latest close
	}
	old.High = max(old.High, new.High) // highest high
	old.Low = min(old.Low, new.Low)    // lowest low
	old.Volume += new.Volume           // total volume
	return old
}

// ToByte converts a CandleStick object to a byte slice.
func (candleStick CandleStick) ToByte() []byte {
	payload, err := json.Marshal(candleStick)
	if err != nil {
		panic("failed to marshal candlestick")
	}
	return payload
}
