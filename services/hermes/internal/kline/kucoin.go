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
	// KucoinSpotWebsocketURL is the WebSocket URL for Kucoin spot trading
	KucoinSpotWebsocketURL = "wss://ws-api.kucoin.com/"

	// KucoinKeepAliveDuration is the default duration for keep-alive ping messages
	KucoinKeepAliveDuration = 30 * time.Second
)

// KucoinKline represents a Kucoin kline WebSocket client that connects to Kucoin's spot trading
// WebSocket API and subscribes to kline data for specified trading pairs.
type KucoinKline struct {
	symbols []string
	conn    *websocket.Conn
	logger  *logrus.Entry
	ctx     context.Context
	done    chan struct{}
	cancel  context.CancelFunc
}

// NewKucoinKline creates a new KucoinKline instance with the specified trading symbols.
// The symbols should be in the format expected by Kucoin (e.g., "BTC-USDT", "ETH-USDT").
func NewKucoinKline(symbols []string) Kline {
	ctx, cancel := context.WithCancel(context.Background())
	return &KucoinKline{
		symbols: symbols,
		logger:  logrus.WithField("broker", "kucoin"),
		ctx:     ctx,
		done:    make(chan struct{}),
		cancel:  cancel,
	}
}

// Connect establishes a WebSocket connection to Kucoin's spot trading API and subscribes
// to kline data for all configured symbols. It also starts a keep-alive routine to maintain
// the connection.
func (k *KucoinKline) Connect() (*websocket.Conn, error) {
	// Connect to websocket
	conn, _, err := websocket.DefaultDialer.Dial(KucoinSpotWebsocketURL, nil)
	if err != nil {
		k.logger.WithError(err).Error(ErrWebSocketConnection)
		return nil, ErrWebSocketConnection
	}

	k.conn = conn

	// Subscribe to kline data for all symbols
	if err := k.subscribeToSymbols(); err != nil {
		conn.Close()
		k.logger.WithError(err).Error(ErrSubscriptionFailed)
		return nil, ErrSubscriptionFailed
	}

	// Start ping goroutine to keep connection alive
	go k.keepAliveRoutine(KucoinKeepAliveDuration)

	return conn, nil
}

// subscribeToSymbols creates and sends subscription requests for all configured symbols
// using the Kucoin kline topic format.
func (k *KucoinKline) subscribeToSymbols() error {
	// Subscribe to kline data for each symbol
	for _, symbol := range k.symbols {
		// Kucoin kline topic format: /market/candles:{symbol}_{interval}
		topic := fmt.Sprintf("/market/candles:%s_1min", strings.ToUpper(symbol))

		// Create subscription request using existing model structure
		req := subscribe.KuCoinWebsocketMessage{
			ID:             time.Now().UnixMilli(),
			Type:           "subscribe",
			Topic:          topic,
			PrivateChannel: false,
			Response:       true,
		}

		// Send subscription request
		if err := k.conn.WriteJSON(req); err != nil {
			k.logger.WithError(err).Error(ErrWriteMessage)
			return ErrWriteMessage
		}
	}

	k.logger.WithField("symbols", k.symbols).Info("Successfully subscribed to kline symbols")
	return nil
}

// keepAliveRoutine sends periodic ping messages to maintain the WebSocket connection.
// It runs in a separate goroutine and stops when the context is cancelled.
func (k *KucoinKline) keepAliveRoutine(duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for {
		select {
		case <-k.ctx.Done():
			return
		case <-ticker.C:
			if err := k.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				k.logger.WithError(err).Error(ErrPingFailed)
				return
			}
		}
	}
}

// ParseMessage unmarshals a JSON message from the Kucoin WebSocket and converts it
// to a CandleStick model using the existing ToCandleStick method.
func (k *KucoinKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var klineMsg kline.KucoinKlineMessage
	if err := json.Unmarshal(msg, &klineMsg); err != nil {
		k.logger.WithError(err).Error(ErrMessageUnmarshal)
		return nil, ErrMessageUnmarshal
	}

	if klineMsg.Topic == "" {
		k.logger.WithField("msg", string(msg)).Error(ErrInvalidMessageFormat)
		return nil, nil
	}

	// Convert kline message to candlestick
	candleStick := klineMsg.ToCandleStick()
	return &candleStick, nil
}

// GetName returns the name of the Kucoin kline broker
func (k *KucoinKline) GetName() string {
	return "kucoin"
}

// Close closes the WebSocket connection and cancels the context
func (k *KucoinKline) Close() {
	k.cancel()
	if k.conn != nil {
		k.conn.Close()
	}
	close(k.done)
}
