package brokers

import (
	"encoding/json"
	"net/url"

	kafka_models "github.com/dejavu-project/pkg/kafka/models"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

// BinanceSymbol represents a Binance WebSocket symbol configuration.
type BinanceSymbol struct {
	symbol   string
	interval string
}

// NewBinanceSymbol creates a new BinanceSymbol instance.
func NewBinanceSymbol(symbol, interval string) *BinanceSymbol {
	return &BinanceSymbol{
		symbol:   symbol,
		interval: interval,
	}
}

// GetURL returns the WebSocket URL for the given symbol and interval.
func (b *BinanceSymbol) GetURL() url.URL {
	return url.URL{
		Scheme: "wss",
		Host:   "stream.binance.com:9443",
		Path:   "/ws/" + b.symbol + "@kline_" + b.interval,
	}
}

// ParseMessage parses a WebSocket message into CandleStick.
func (b *BinanceSymbol) ParseMessage(message []byte) (kafka_models.CandleStick, error) {
	// Parse data into Kline
	var klineData models.BinanceKline
	err := json.Unmarshal(message, &klineData)

	// Parse kline into candlestick
	candlestick := klineData.ToCandleStick()

	return candlestick, err
}

// GetName returns the name of the broker.
func (b *BinanceSymbol) GetName() string {
	return "binance"
}
