package subscribe

// BybitWebsocketMessage represents the request payload
// sent to Bybit's WebSocket API for subscription.
type BybitWebsocketMessage struct {
	Op   string   `json:"op"`
	Args []string `json:"args"`
}

// NewBybitKlineSubscribeMsg creates a new subscription message
// for Bybit Kline streams based on given symbols and interval.
func NewBybitKlineSubscribeMsg(symbols []string) BybitWebsocketMessage {
	return BybitWebsocketMessage{
		Op:   "subscribe",
		Args: symbols,
	}
}
