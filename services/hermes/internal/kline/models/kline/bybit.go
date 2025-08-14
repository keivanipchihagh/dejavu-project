package kline

import (
	"strings"
	"time"

	"github.com/dejavu-project/pkg/utils"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// BybitKlineMessage is a message returned by Bybit WebSocket API
// See: https://bybit-exchange.github.io/docs/v5/websocket/public/kline
type BybitKlineMessage struct {
	Topic string `json:"topic"` // Subscription topic (e.g., "kline.5.BTCUSDT")
	Data  []struct {
		Start     int64  `json:"start"`     // Kline start time in ms
		End       int64  `json:"end"`       // Kline end time in ms
		Interval  string `json:"interval"`  // Interval in minutes (string)
		Open      string `json:"open"`      // Open price as string
		Close     string `json:"close"`     // Close price as string
		High      string `json:"high"`      // High price as string
		Low       string `json:"low"`       // Low price as string
		Volume    string `json:"volume"`    // Base asset volume
		Turnover  string `json:"turnover"`  // Quote asset volume
		Confirm   bool   `json:"confirm"`   // Whether this kline is closed
		Timestamp int64  `json:"timestamp"` // Event timestamp in ms
	} `json:"data"`
	TS   int64  `json:"ts"`   // Server timestamp in ms
	Type string `json:"type"` // Message type (e.g., "snapshot", "delta")
}

// ToCandleStick maps the internal BybitKlineMessage to the generic CandleStick model.
func (k BybitKlineMessage) ToCandleStick() models.CandleStick {
	data := k.Data[0]
	return models.CandleStick{
		EventTime:      time.UnixMilli(k.TS),
		Broker:         "bybit",
		Symbol:         k.parseSymbol(k.Topic),
		Timestamp:      time.UnixMilli(data.Start),
		Interval:       k.parseInterval(data.Interval),
		Open:           utils.ParseDecimal(data.Open),
		High:           utils.ParseDecimal(data.High),
		Low:            utils.ParseDecimal(data.Low),
		Close:          utils.ParseDecimal(data.Close),
		Volume:         utils.ParseDecimal(data.Volume),
		NumberOfTrades: 0, // Bybit doesn't provide this field
	}
}

// parseSymbol extracts the trading pair from a Bybit topic string.
func (k BybitKlineMessage) parseSymbol(symbol string) string {
	parts := strings.Split(symbol, ".")
	return parts[2]
}

// parseInterval converts the timeframe from a Bybit interval string.
func (k BybitKlineMessage) parseInterval(interval string) string {
	return interval + "m"
}
