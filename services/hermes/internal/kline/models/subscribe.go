package models

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// ===========================================================================
// Bybit Subscription
// See: https://bybit-exchange.github.io/docs/v5/ws/connect#how-to-subscribe-to-topics
// ===========================================================================

type BybitSubscribeMessage struct {
	ReqId string   `json:"req_id"`
	Op    string   `json:"op"`
	Args  []string `json:"args"`
}

func NewBybitSubscribeMessage(symbols []string) BybitSubscribeMessage {

	var topics []string
	for _, symbol := range symbols {
		topic := fmt.Sprintf("kline.1.%s", strings.ToUpper(symbol)) // kline.{interval}.{symbol}
		topics = append(topics, topic)
	}

	return BybitSubscribeMessage{
		ReqId: strconv.Itoa(rand.Int()),
		Op:    "subscribe",
		Args:  topics,
	}
}

// ===========================================================================
// KuCoin Subscription
// See: https://www.kucoin.com/docs/websocket/basic-info/subscribe/introduction
// ===========================================================================

type KuCoinSubscribeMessage struct {
	ID             int64  `json:"id"` // Unique identifier
	Type           string `json:"type"`
	Topic          string `json:"topic"`
	PrivateChannel bool   `json:"privateChannel"` // Adopted the private channel or not
	Response       bool   `json:"response"`       // Whether the server needs to return the receipt information of this subscription or not.
}

func NewKuCoinTickerSubscribeMsg(symbols []string) KuCoinSubscribeMessage {

	var topics []string
	for _, symbol := range symbols {
		topic := fmt.Sprintf("%s_1min", strings.ToUpper(symbol)) // {symbol}_{interval}
		topics = append(topics, topic)
	}

	return KuCoinSubscribeMessage{
		ID:             rand.Int63(),
		Type:           "subscribe",
		Topic:          "/market/ticker:" + strings.Join(topics, ","),
		PrivateChannel: false,
		Response:       true,
	}
}

// ===========================================================================
// Binance Subscription
// See: https://developers.binance.com/docs/derivatives/usds-margined-futures/websocket-market-streams/Live-Subscribing-Unsubscribing-to-streams
// ===========================================================================

type BinanceSubscribeMessage struct {
	Method string   `json:"method"`
	Params []string `json:"params"`
	ID     int      `json:"id"`
}

func NewBinanceKlineSubscribeMsg(symbols []string) BinanceSubscribeMessage {
	params := make([]string, len(symbols))
	for i, s := range symbols {
		params[i] = s + "@kline_1m"
	}

	var topics []string
	for _, symbol := range symbols {
		topic := fmt.Sprintf("%s@kline_1m", strings.ToLower(symbol)) // {symbol}@kline_{interval}
		topics = append(topics, topic)
	}

	return BinanceSubscribeMessage{
		ID:     rand.Int(),
		Method: "SUBSCRIBE",
		Params: topics,
	}
}
