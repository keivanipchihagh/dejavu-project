package kline

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/gorilla/websocket"
)

// BinanceKline encapsulates configuration and logging
// for connecting to Binance's kline (candlestick) WebSocket streams.
type BinanceKline struct {
	url url.URL // url is the full WebSocket endpoint for fetching kline data.
}

type Kline interface {
	GetName() string
	Connect(ctx context.Context) (*websocket.Conn, error)
	ParseMessage(msg []byte) (*models.CandleStick, error)
}

// NewBinanceKline constructs a new BinanceKline client.
func NewBinanceKline(symbol string) Kline {
	return &BinanceKline{
		url: url.URL{
			Scheme: "wss",
			Host:   "stream.binance.com:9443",
			Path:   "/ws/" + symbol + "@kline_1m",
		},
	}
}

// Connect establishes a WebSocket connection to Binance for the specified symbol.
// It dials the constructed URL in the provided context, logs connection status,
// and returns the WebSocket connection and any error encountered.
func (b *BinanceKline) Connect(ctx context.Context) (*websocket.Conn, error) {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, b.url.String(), nil)
	return conn, err // Propagate dialing error upward
}

// ParseMessage unmarshals a raw WebSocket JSON payload into the
// CandleStick model and returns it, or an error if parsing fails.
func (b *BinanceKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var km models.BinanceKlineMessage
	if err := json.Unmarshal(msg, &km); err != nil {
		return nil, err
	}
	cs := km.ToCandleStick() // Convert to CandleStick type
	return &cs, nil
}

// GetName returns the name of the BinanceKline instance.
func (b *BinanceKline) GetName() string {
	return "binance"
}
