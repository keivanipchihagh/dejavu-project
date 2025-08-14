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
	// BinanceSpotWebsocketURL is the WebSocket URL for Binance spot trading
	BinanceSpotWebsocketURL = "wss://stream.binance.com:9443/ws"

	// BinanceKeepAliveDuration is the default duration for keep-alive ping messages
	BinanceKeepAliveDuration = 30 * time.Second
)

// BinanceKline represents a Binance kline WebSocket client that connects to Binance's spot trading
// WebSocket API and subscribes to kline data for specified trading pairs.
type BinanceKline struct {
	symbols []string
	conn    *websocket.Conn
	logger  *logrus.Entry
	ctx     context.Context
	done    chan struct{}
	cancel  context.CancelFunc
}

// NewBinanceKline creates a new BinanceKline instance with the specified trading symbols.
// The symbols should be in the format expected by Binance (e.g., "BTCUSDT", "ETHUSDT").
func NewBinanceKline(symbols []string) Kline {
	ctx, cancel := context.WithCancel(context.Background())
	return &BinanceKline{
		symbols: symbols,
		logger:  logrus.WithField("broker", "binance"),
		ctx:     ctx,
		done:    make(chan struct{}),
		cancel:  cancel,
	}
}

// Connect establishes a WebSocket connection to Binance's spot trading API and subscribes
// to kline data for all configured symbols. It also starts a keep-alive routine to maintain
// the connection.
func (b *BinanceKline) Connect() (*websocket.Conn, error) {
	// Connect to websocket
	conn, _, err := websocket.DefaultDialer.Dial(BinanceSpotWebsocketURL, nil)
	if err != nil {
		b.logger.WithError(err).Error(ErrWebSocketConnection)
		return nil, ErrWebSocketConnection
	}

	b.conn = conn

	// Subscribe to kline data for all symbols
	if err := b.subscribeToSymbols(); err != nil {
		conn.Close()
		b.logger.WithError(err).Error(ErrSubscriptionFailed)
		return nil, ErrSubscriptionFailed
	}

	// Start ping goroutine to keep connection alive
	go b.keepAliveRoutine(BinanceKeepAliveDuration)

	return conn, nil
}

// subscribeToSymbols creates and sends subscription requests for all configured symbols
// using the Binance kline topic format.
func (b *BinanceKline) subscribeToSymbols() error {
	// Prepare subscription topics for each symbol
	var topics []string
	for _, symbol := range b.symbols {
		// Binance spot kline topic format: {symbol}@kline_{interval}
		topic := fmt.Sprintf("%s@kline_1m", strings.ToLower(symbol))
		topics = append(topics, topic)
	}

	// Create subscription request using existing model
	req := subscribe.NewBinanceKlineSubscribeMsg(topics, "1m", 1)

	// Send subscription request
	if err := b.conn.WriteJSON(req); err != nil {
		b.logger.WithError(err).Error(ErrWriteMessage)
		return ErrWriteMessage
	}

	b.logger.WithField("symbols", b.symbols).Info("Successfully subscribed to kline symbols")
	return nil
}

// keepAliveRoutine sends periodic ping messages to maintain the WebSocket connection.
// It runs in a separate goroutine and stops when the context is cancelled.
func (b *BinanceKline) keepAliveRoutine(duration time.Duration) {
	ticker := time.NewTicker(duration)
	defer ticker.Stop()

	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			if err := b.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				b.logger.WithError(err).Error(ErrPingFailed)
				return
			}
		}
	}
}

// ParseMessage unmarshals a JSON message from the Binance WebSocket and converts it
// to a CandleStick model using the existing ToCandleStick method.
func (b *BinanceKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var klineMsg kline.BinanceKlineMessage
	if err := json.Unmarshal(msg, &klineMsg); err != nil {
		b.logger.WithError(err).Error(ErrMessageUnmarshal)
		return nil, ErrMessageUnmarshal
	}

	if klineMsg.EventType != "kline" {
		b.logger.WithField("msg", string(msg)).Error(ErrInvalidMessageFormat)
		return nil, nil
	}

	// Convert kline message to candlestick
	candleStick := klineMsg.ToCandleStick()
	return &candleStick, nil
}

// GetName returns the name of the Binance kline broker
func (b *BinanceKline) GetName() string {
	return "binance"
}

// Close closes the WebSocket connection and cancels the context
func (b *BinanceKline) Close() {
	b.cancel()
	if b.conn != nil {
		b.conn.Close()
	}
	close(b.done)
}
