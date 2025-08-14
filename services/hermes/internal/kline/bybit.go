package kline

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dejavu-project/services/hermes/internal/kline/models/kline"
	"github.com/dejavu-project/services/hermes/internal/kline/models/subscribe"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

const (
	// BybitSpotWebsocketURL is the WebSocket URL for Bybit spot trading
	BybitSpotWebsocketURL = "wss://stream.bybit.com/v5/public/spot"

	// BybitKeepAliveDuration is the default duration for keep-alive ping messages
	BybitKeepAliveDuration = 30 * time.Second
)

// BybitKline represents a Bybit kline WebSocket client that connects to Bybit's spot trading
// WebSocket API and subscribes to kline data for specified trading pairs.
type BybitKline struct {
	klineStr
}

// NewBybitKline creates a new BybitKline instance with the specified trading symbols.
// The symbols should be in the format expected by Bybit (e.g., "BTCUSDT", "ETHUSDT").
func NewBybitKline(symbols []string) Kline {
	ctx, cancel := context.WithCancel(context.Background())
	return &BybitKline{
		klineStr: klineStr{
			Symbols: symbols,
			Logger:  logrus.WithField("broker", "bybit"),
			Ctx:     ctx,
			Cancel:  cancel,
			Name:    "bybit",
		},
	}
}

// Connect establishes a WebSocket connection to Bybit's spot trading API and subscribes
// to kline data for all configured symbols. It also starts a keep-alive routine to maintain
// the connection.
func (b *BybitKline) Connect() (*websocket.Conn, error) {
	// Connect to websocket
	conn, _, err := websocket.DefaultDialer.Dial(BybitSpotWebsocketURL, nil)
	if err != nil {
		b.Logger.WithError(err).Error(ErrWebSocketConnection)
		return nil, ErrWebSocketConnection
	}

	b.Conn = conn

	// Subscribe to kline data for all symbols
	if err := b.subscribeToSymbols(); err != nil {
		conn.Close()
		b.Logger.WithError(err).Error(ErrSubscriptionFailed)
		return nil, ErrSubscriptionFailed
	}

	// Start ping goroutine to keep connection alive
	go b.keepAliveRoutine(BybitKeepAliveDuration)

	return conn, nil
}

// subscribeToSymbols creates and sends subscription requests for all configured symbols
// using the Bybit kline topic format.
func (b *BybitKline) subscribeToSymbols() error {
	// Prepare subscription topics for each symbol
	var topics []string
	for _, symbol := range b.Symbols {
		// Bybit spot kline topic format: kline.{interval}.{symbol}
		topic := fmt.Sprintf("kline.1m.%s", strings.ToUpper(symbol))
		topics = append(topics, topic)
	}

	// Create subscription request using existing model
	req := subscribe.NewBybitKlineSubscribeMsg(topics)

	// Send subscription request
	if err := b.Conn.WriteJSON(req); err != nil {
		b.Logger.WithError(err).Error(ErrWriteMessage)
		return ErrWriteMessage
	}

	b.Logger.WithField("symbols", b.Symbols).Info("Successfully subscribed to kline symbols")
	return nil
}

// keepAliveRoutine sends periodic ping messages to maintain the WebSocket connection.
// It runs in a separate goroutine and stops when the context is cancelled.
func (b *BybitKline) keepAliveRoutine(duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for {
		select {
		case <-b.Ctx.Done():
			return
		case <-ticker.C:
			if err := b.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				b.Logger.WithError(err).Error(ErrPingFailed)
				return
			}
		}
	}
}

// ParseMessage unmarshals a JSON message from the Bybit WebSocket and converts it
// to a CandleStick model using the existing ToCandleStick method.
func (b *BybitKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var klineMsg kline.BybitKlineMessage
	if err := json.Unmarshal(msg, &klineMsg); err != nil {
		b.Logger.WithError(err).Error(ErrMessageUnmarshal)
		return nil, ErrMessageUnmarshal
	}

	if klineMsg.Topic == "" {
		b.Logger.WithField("msg", string(msg)).Error(ErrInvalidMessageFormat)
		return nil, nil
	}

	// Convert kline message to candlestick
	candleStick := klineMsg.ToCandleStick()
	return &candleStick, nil
}
