package models

import (
	"strings"
	"time"

	"github.com/dejavu-project/pkg/utils"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// ===========================================================================
// Binance Kline
// See: https://developers.binance.com/docs/derivatives/usds-margined-futures/websocket-market-streams/Kline-Candlestick-Streams
// ===========================================================================

type BinanceKlineMessage struct {
	EventType string `json:"e"` // Event type (e.g., "kline")
	EventTime int64  `json:"E"` // Event timestamp in ms
	Symbol    string `json:"s"` // Trading pair symbol (uppercase)
	Kline     struct {
		Symbol              string `json:"s"` // Symbol repeated inside kline data
		OpenTime            int64  `json:"t"` // Kline start time in ms
		Interval            string `json:"i"` // Interval (e.g., "1m")
		FirstTradeID        int64  `json:"f"` // First trade ID in this kline
		LastTradeID         int64  `json:"L"` // Last trade ID in this kline
		OpenPrice           string `json:"o"` // Open price as string
		ClosePrice          string `json:"c"` // Close price as string
		HighPrice           string `json:"h"` // High price as string
		LowPrice            string `json:"l"` // Low price as string
		Volume              string `json:"v"` // Base asset volume as string
		NumberOfTrades      int64  `json:"n"` // Number of trades in this kline
		IsClosed            bool   `json:"x"` // Whether this kline is closed
		QuoteAssetVolume    string `json:"q"` // Quote asset volume as string
		TakerBuyBaseVolume  string `json:"V"` // Taker buy base volume
		TakerBuyQuoteVolume string `json:"Q"` // Taker buy quote volume
		Ignore              string `json:"B"` // Ignore field
	} `json:"k"`
}

// ToCandleStick maps the internal BinanceKlineMessage to the generic CandleStick model.
func (k BinanceKlineMessage) ToCandleStick() models.CandleStick {
	return models.CandleStick{
		EventTime:      time.UnixMilli(k.EventTime),
		Broker:         "binance",
		Symbol:         k.parseSymbol(k.Symbol),
		Timestamp:      time.UnixMilli(k.Kline.OpenTime),
		Interval:       k.parseInterval(k.Kline.Interval),
		Open:           utils.ParseDecimal(k.Kline.OpenPrice),
		High:           utils.ParseDecimal(k.Kline.HighPrice),
		Low:            utils.ParseDecimal(k.Kline.LowPrice),
		Close:          utils.ParseDecimal(k.Kline.ClosePrice),
		Volume:         utils.ParseDecimal(k.Kline.Volume),
		NumberOfTrades: k.Kline.NumberOfTrades,
	}
}

// parseSymbol extracts the trading pair from a Binance topic string.
func (k BinanceKlineMessage) parseSymbol(symbol string) string {
	return symbol
}

// parseInterval converts the timeframe from a Binance interval string.
func (k BinanceKlineMessage) parseInterval(interval string) string {
	return interval
}

// ===========================================================================
// Bybit Kline
// See: https://bybit-exchange.github.io/docs/v5/websocket/public/kline
// ===========================================================================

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

// ===========================================================================
// Kucoin Kline
// See: https://www.kucoin.com/docs/websocket/spot-trading/public-channels/klines
// ===========================================================================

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
