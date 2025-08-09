package kline

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
)

// BinanceKline encapsulates configuration and logging
// for connecting to Binance's kline (candlestick) WebSocket streams.
type BinanceKline struct {
	url              url.URL
	HandshakeTimeout time.Duration
}

// Kline interface defines the contract for kline data providers
type Kline interface {
	GetName() string
	Connect(ctx context.Context) (*websocket.Conn, error)
	ParseMessage(msg []byte) (*models.CandleStick, error)
}

// NewBinanceKline constructs a new BinanceKline client with default configuration.
func NewBinanceKline(symbol string) Kline {
	return &BinanceKline{
		url: url.URL{
			Scheme: "wss",
			Host:   "stream.binance.com:9443",
			Path:   "/ws/" + symbol + "@kline_1m",
		},
		HandshakeTimeout: 10 * time.Second,
	}
}

// Connect establishes a WebSocket connection to Binance for the specified symbol.
// It dials the constructed URL in the provided context with timeout configuration,
// and returns the WebSocket connection and any error encountered.
func (b *BinanceKline) Connect(ctx context.Context) (*websocket.Conn, error) {
	// Create a dialer with timeout
	dialer := websocket.Dialer{HandshakeTimeout: b.HandshakeTimeout}

	conn, _, err := dialer.DialContext(ctx, b.url.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Binance WebSocket: %w", err)
	}

	return conn, nil
}

// ParseMessage unmarshals a raw WebSocket JSON payload into the
// CandleStick model and returns it, or an error if parsing fails.
func (b *BinanceKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var km models.BinanceKlineMessage
	if err := json.Unmarshal(msg, &km); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Binance kline message: %w", err)
	}
	cs := km.ToCandleStick() // Convert to CandleStick type
	return &cs, nil
}

// GetName returns the name of the BinanceKline instance.
func (b *BinanceKline) GetName() string {
	return "binance"
}
