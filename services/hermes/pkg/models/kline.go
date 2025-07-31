package models

import (
	"strconv"

	"github.com/dejavu-project/pkg/utils"
)

// BinanceKline is a message returned by Binance WebSocket API
// https://developers.binance.com/docs/derivatives/usds-margined-futures/websocket-market-streams/Kline-Candlestick-Streams
type BinanceKline struct {
	EventType string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	Kline     struct {
		Symbol              string `json:"s"`
		OpenTime            int64  `json:"t"`
		CloseTime           int64  `json:"T"`
		Interval            string `json:"i"`
		FirstTradeID        int64  `json:"f"`
		LastTradeID         int64  `json:"L"`
		OpenPrice           string `json:"o"`
		ClosePrice          string `json:"c"`
		HighPrice           string `json:"h"`
		LowPrice            string `json:"l"`
		Volume              string `json:"v"`
		NumberOfTrades      int64  `json:"n"`
		IsClosed            bool   `json:"x"`
		QuoteAssetVolume    string `json:"q"`
		TakerBuyBaseVolume  string `json:"V"`
		TakerBuyQuoteVolume string `json:"Q"`
		Ignore              string `json:"B"`
	} `json:"k"`
}

func (k BinanceKline) ToCandleStick() CandleStick {
	return CandleStick{
		Broker:    "binance",
		Symbol:    k.Symbol,
		Timestamp: k.Kline.OpenTime * 1000, // ms
		Timeframe: "1m",
		Open:      utils.ParseFloat(k.Kline.OpenPrice),
		High:      utils.ParseFloat(k.Kline.HighPrice),
		Low:       utils.ParseFloat(k.Kline.LowPrice),
		Close:     utils.ParseFloat(k.Kline.ClosePrice),
		Volume:    utils.ParseFloat(k.Kline.Volume),
	}
}

// KucoinKline represents the WebSocket message structure for KuCoin kline updates.
// https://www.kucoin.com/docs/websocket/spot-trading/public-channels/klines
type KucoinKline struct {
	Type    string `json:"type"`
	Topic   string `json:"topic"`
	Subject string `json:"subject"`

	Data struct {
		Symbol  string   `json:"symbol"`
		Candles []string `json:"candles"`
		Time    int64    `json:"time"`
	} `json:"data"`
}

func (k KucoinKline) ToCandleStick() CandleStick {
	startTimeSec, _ := strconv.ParseInt(k.Data.Candles[0], 10, 64)

	return CandleStick{
		Broker:    "kucoin",
		Symbol:    k.Data.Symbol,
		Timestamp: startTimeSec * 1000, // ms
		Timeframe: "1m",
		Open:      utils.ParseFloat(k.Data.Candles[1]),
		High:      utils.ParseFloat(k.Data.Candles[3]),
		Low:       utils.ParseFloat(k.Data.Candles[4]),
		Close:     utils.ParseFloat(k.Data.Candles[2]),
		Volume:    utils.ParseFloat(k.Data.Candles[5]),
	}
}
