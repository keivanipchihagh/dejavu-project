package models

import (
	"strconv"

	"github.com/dejavu-project/pkg/kafka/models"
	"github.com/dejavu-project/pkg/utils"
)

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

func (k KucoinKline) ToCandleStick() models.CandleStick {
	startTimeSec, _ := strconv.ParseInt(k.Data.Candles[0], 10, 64)

	return models.CandleStick{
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
