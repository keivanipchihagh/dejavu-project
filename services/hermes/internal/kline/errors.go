package kline

import (
	"errors"
)

// Common kline-related errors
var (
	// ErrWebSocketConnection represents a failure to establish WebSocket connection
	ErrWebSocketConnection = errors.New("failed to connect to websocket")

	// ErrSubscriptionFailed represents a failure to subscribe to symbols
	ErrSubscriptionFailed = errors.New("failed to subscribe to symbol(s)")

	// ErrMessageUnmarshal represents a failure to unmarshal WebSocket messages
	ErrMessageUnmarshal = errors.New("failed to unmarshal kline message")

	// ErrInvalidMessageFormat represents an invalid message format
	ErrInvalidMessageFormat = errors.New("invalid kline message format")

	// ErrPingFailed represents a failure to send ping message
	ErrPingFailed = errors.New("failed to send ping message")

	// ErrWriteMessage represents a failure to write message to WebSocket
	ErrWriteMessage = errors.New("failed to write message to websocket")
)
