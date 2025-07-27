package models

import (
	"github.com/dejavu-project/pkg/kafka/models"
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

func (k BinanceKline) ToCandleStick() models.CandleStick {
	return models.CandleStick{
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
