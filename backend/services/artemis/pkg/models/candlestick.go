package models

import (
	"fmt"
	"time"
)

// CandleStick represents a unified candlestick data structure that abstracts
// the differences between various cryptocurrency exchange APIs (Binance, Bybit, Kucoin).
// It provides a standardized format for OHLCV (Open, High, Low, Close, Volume) data
// along with metadata about the trading session.
type CandleStick struct {
	// EventTime is the timestamp when this candlestick event was received by the system
	// (in milliseconds since Unix epoch). This is typically the server timestamp
	// from the exchange API response.
	EventTime time.Time `json:"event_time"`

	// Broker identifies the source exchange (e.g., "binance", "bybit", "kucoin").
	// This field helps track the origin of the data and can be used for
	// exchange-specific processing or analysis.
	BrokerId int32 `json:"broker_id"`

	// Symbol represents the trading pair (e.g., "BTCUSDT", "ETHUSDT").
	// The format is typically BASEQUOTE where BASE is the asset being traded
	// and QUOTE is the asset used for pricing.
	SymbolId int32 `json:"symbol_id"`

	// Timestamp is the opening time of the candlestick period
	// (in milliseconds since Unix epoch). This represents when the
	// candlestick period began.
	Timestamp time.Time `json:"timestamp"`

	// Interval specifies the time duration of the candlestick period.
	// Common values include: "1m", "5m", "15m", "1h", "4h", "1d".
	// The format follows the pattern: <number><unit> where unit can be
	// m (minutes), h (hours), d (days), w (weeks).
	Interval string `json:"interval"`

	// Open is the opening price of the trading period.
	// This is the price at which the first trade occurred in this candlestick.
	Open float64 `json:"open"`

	// High is the highest price reached during the trading period.
	// This represents the peak price within the candlestick timeframe.
	High float64 `json:"high"`

	// Low is the lowest price reached during the trading period.
	// This represents the lowest price within the candlestick timeframe.
	Low float64 `json:"low"`

	// Close is the closing price of the trading period.
	// This is the price at which the last trade occurred in this candlestick.
	Close float64 `json:"close"`

	// Volume represents the total trading volume of the base asset
	// during this candlestick period. For example, if the symbol is BTCUSDT,
	// this would be the total amount of BTC traded.
	Volume float64 `json:"volume"`

	// NumberOfTrades indicates the total number of trades that occurred
	// during this candlestick period. This provides insight into market
	// activity and liquidity. Note that not all exchanges provide this data.
	NumberOfTrades int64 `json:"number_of_trades"`
}

func (cs CandleStick) String() string {
	return fmt.Sprintf("CandleStick{Timestamp: %s, SymbolId: %d, BrokerId: %d}", cs.Timestamp, cs.SymbolId, cs.BrokerId)
}
