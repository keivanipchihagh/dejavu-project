package kline

import (
	"strings"
	"time"

	"github.com/dejavu-project/pkg/utils"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// KucoinKlineMessage is a message returned by Kucoin WebSocket API
// See: https://www.kucoin.com/docs/websocket/spot-trading/public-channels/klines
type KucoinKlineMessage struct {
	Type    string `json:"type"`    // Message type (e.g., "message")
	Topic   string `json:"topic"`   // Subscription topic (e.g., "/market/candles:BTC-USDT_1hour")
	Subject string `json:"subject"` // Event subject (e.g., "trade.candles.update"`
	Data    struct {
		Symbol  string   `json:"symbol"`  // Trading pair symbol (e.g., "BTC-USDT")
		Candles []string `json:"candles"` // Candle data array
		Time    int64    `json:"time"`    // Event timestamp in microseconds
	} `json:"data"`
}

// ToCandleStick maps the internal KucoinKlineMessage to the generic CandleStick model.
func (k KucoinKlineMessage) ToCandleStick() models.CandleStick {
	if len(k.Data.Candles) < 7 {
		return models.CandleStick{}
	}

	openTime := utils.ParseInt64(k.Data.Candles[0]) * 1000
	interval := k.parseInterval(k.Topic)

	return models.CandleStick{
		EventTime:      time.UnixMicro(k.Data.Time),
		Broker:         "kucoin",
		Symbol:         k.parseSymbol(k.Topic),
		Timestamp:      time.UnixMilli(openTime),
		Interval:       interval,
		Open:           utils.ParseDecimal(k.Data.Candles[1]),
		High:           utils.ParseDecimal(k.Data.Candles[3]),
		Low:            utils.ParseDecimal(k.Data.Candles[4]),
		Close:          utils.ParseDecimal(k.Data.Candles[2]),
		Volume:         utils.ParseDecimal(k.Data.Candles[5]),
		NumberOfTrades: 0, // Kucoin doesn't provide this field
	}
}

// parseSymbol extracts the trading pair from a Kucoin topic string.
func (k KucoinKlineMessage) parseSymbol(topic string) string {
	// Extract symbol from topic format: "/market/candles:BTC-USDT_1hour"
	parts := strings.Split(topic, ":")
	symbolPart := strings.Split(parts[1], "_")[0]
	return strings.ToLower(strings.ReplaceAll(symbolPart, "-", ""))
}

// parseInterval converts the timeframe from a Kucoin interval string.
func (k KucoinKlineMessage) parseInterval(interval string) string {
	parts := strings.Split(interval, "_")
	interval = parts[1]
	interval = strings.ReplaceAll(interval, "min", "m")
	interval = strings.ReplaceAll(interval, "hour", "h")
	interval = strings.ReplaceAll(interval, "day", "d")
	return interval
}
