package kline

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/dejavu-project/pkg/utils"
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

// BinanceKline is a message returned by Binance WebSocket API
// Wee: https://developers.binance.com/docs/derivatives/usds-margined-futures/websocket-market-streams/Kline-Candlestick-Streams
type KlineMessage struct {
	EventType string `json:"e"` // Event type (e.g., "kline")
	EventTime int64  `json:"E"` // Event timestamp in ms
	Symbol    string `json:"s"` // Trading pair symbol (uppercase)
	Kline     struct {
		Symbol              string `json:"s"` // Symbol repeated inside kline data
		OpenTime            int64  `json:"t"` // Kline start time in ms
		CloseTime           int64  `json:"T"` // Kline close time in ms
		Interval            string `json:"i"` // Interval (e.g., "1m")
		FirstTradeID        int64  `json:"f"` // First trade ID in this kline
		LastTradeID         int64  `json:"L"` // Last trade ID in this kline
		OpenPrice           string `json:"o"` // Open price as string
		ClosePrice          string `json:"c"` // Close price as string
		HighPrice           string `json:"h"` // High price as string
		LowPrice            string `json:"l"` // Low price as string
		Volume              string `json:"v"` // Base asset volume as string
		NumberOfTrades      int64  `json:"n"` // Number of trades in this kline
		IsClosed            bool   `json:"x"` // Whether this kline is closed
		QuoteAssetVolume    string `json:"q"` // Quote asset volume as string
		TakerBuyBaseVolume  string `json:"V"` // Taker buy base volume
		TakerBuyQuoteVolume string `json:"Q"` // Taker buy quote volume
		Ignore              string `json:"B"` // Ignore field
	} `json:"k"`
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

// toCandleStick maps the internal KlineMessage to the generic CandleStick model.
// It uses utils.ParseFloat to safely convert string prices/volumes to float64.
func (k KlineMessage) toCandleStick() models.CandleStick {
	return models.CandleStick{
		EventTime: k.EventTime,
		Broker:    "binance",
		Symbol:    k.Symbol,
		Timestamp: k.Kline.OpenTime * 1000, // ms
		Timeframe: "1m",
		Open:      utils.ParseFloat(k.Kline.OpenPrice),
		High:      utils.ParseFloat(k.Kline.HighPrice),
		Low:       utils.ParseFloat(k.Kline.LowPrice),
		Close:     utils.ParseFloat(k.Kline.ClosePrice),
		Volume:    utils.ParseFloat(k.Kline.Volume),
	}
}

// ParseMessage unmarshals a raw WebSocket JSON payload into the
// CandleStick model and returns it, or an error if parsing fails.
func (b *BinanceKline) ParseMessage(msg []byte) (*models.CandleStick, error) {
	var km KlineMessage
	if err := json.Unmarshal(msg, &km); err != nil {
		return nil, err
	}
	cs := km.toCandleStick() // Convert to CandleStick type
	return &cs, nil
}

// GetName returns the name of the BinanceKline instance.
func (b *BinanceKline) GetName() string {
	return "binance"
}
