package subscribe

// KuCoinWebsocketMessage represents the request payload
// sent to KuCoin's WebSocket API for subscription.
type KuCoinWebsocketMessage struct {
	ID             int64  `json:"id"`             // Unique request ID (timestamp or custom unique number)
	Type           string `json:"type"`           // e.g. "subscribe"
	Topic          string `json:"topic"`          // e.g. "/market/ticker:BTC-USDT"
	PrivateChannel bool   `json:"privateChannel"` // true = private channel, false = public
	Response       bool   `json:"response"`       // true = server sends receipt, false = no receipt
}

// NewKuCoinTickerSubscribeMsg creates a subscription message
// for KuCoin spot ticker stream for a single trading pair.
// Example: NewKuCoinTickerSubscribeMsg("BTC-USDT", 1545910660739)
func NewKuCoinTickerSubscribeMsg(symbol string, id int64) KuCoinWebsocketMessage {
	return KuCoinWebsocketMessage{
		ID:             id,
		Type:           "subscribe",
		Topic:          "/market/ticker:" + symbol,
		PrivateChannel: false,
		Response:       true,
	}
}
