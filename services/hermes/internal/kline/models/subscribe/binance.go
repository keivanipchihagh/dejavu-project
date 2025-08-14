package subscribe

// BinanceWebsocketMessage represents the request payload
// sent to Binance's WebSocket API for subscription.
type BinanceWebsocketMessage struct {
	Method string   `json:"method"`
	Params []string `json:"params"`
	ID     int      `json:"id"`
}

// NewBinanceKlineSubscribeMsg creates a new subscription message
// for Binance Kline streams based on given symbols and interval.
func NewBinanceKlineSubscribeMsg(symbols []string, interval string, id int) BinanceWebsocketMessage {
	params := make([]string, len(symbols))
	for i, s := range symbols {
		params[i] = s + "@kline_" + interval
	}

	return BinanceWebsocketMessage{
		Method: "SUBSCRIBE",
		Params: params,
		ID:     id,
	}
}
