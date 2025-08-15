package kline

import "errors"

var (
	ErrWebSocketConnection  = errors.New("failed to connect to websocket")
	ErrSubscriptionFailed   = errors.New("failed to subscribe to symbols")
	ErrWriteMessage         = errors.New("failed to write message to websocket")
	ErrPingFailed           = errors.New("failed to send ping message to websocket")
	ErrMessageUnmarshal     = errors.New("failed to unmarshal message from websocket")
	ErrInvalidMessageFormat = errors.New("invalid message format from websocket")
	ErrAuthFailed           = errors.New("failed to authenticate with Kucoin")
)
