package kline

import (
	"strings"

	"github.com/dejavu-project/pkg/utils"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// BinanceKline is a message returned by Binance WebSocket API
// Wee: https://developers.binance.com/docs/derivatives/usds-margined-futures/websocket-market-streams/Kline-Candlestick-Streams
type BinanceKlineMessage struct {
	EventType string `json:"e"` // Event type (e.g., "kline")
	EventTime int64  `json:"E"` // Event timestamp in ms
	Symbol    string `json:"s"` // Trading pair symbol (uppercase)
	Kline     struct {
		Symbol              string `json:"s"` // Symbol repeated inside kline data
		OpenTime            int64  `json:"t"` // Kline start time in ms
		CloseTime           int64  `json:"T"` // Kline close time in ms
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
		EventTime:      k.EventTime,
		Broker:         "binance",
		Symbol:         k.parseSymbol(k.Symbol),
		Timestamp:      k.Kline.OpenTime,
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
func (k BinanceKlineMessage) parseSymbol(topic string) string {
	parts := strings.Split(topic, ".")
	return parts[2]
}

// parseInterval converts the timeframe from a Binance interval string.
func (k BinanceKlineMessage) parseInterval(ts string) string {
	return ts
}
