package kline

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestBinanceKlineMessage_ToCandleStick(t *testing.T) {
	// Test data based on the official Binance example
	jsonData := `{
		"e": "kline",
		"E": 1638747660000,
		"s": "BTCUSDT",
		"k": {
			"t": 1638747660000,
			"T": 1638747719999,
			"s": "BTCUSDT",
			"i": "1m",
			"f": 100,
			"L": 200,
			"o": "0.0010",
			"c": "0.0020",
			"h": "0.0025",
			"l": "0.0015",
			"v": "1000",
			"n": 100,
			"x": false,
			"q": "1.0000",
			"V": "500",
			"Q": "0.500",
			"B": "123456"
		}
	}`

	var klineMsg BinanceKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	// Convert to CandleStick
	candleStick := klineMsg.ToCandleStick()

	// Verify the conversion
	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1638747660000),
		Broker:         "binance",
		Symbol:         "BTCUSDT",
		Timestamp:      time.UnixMilli(1638747660000),
		Interval:       "1m",
		Open:           decimal.RequireFromString("0.0010"),
		High:           decimal.RequireFromString("0.0025"),
		Low:            decimal.RequireFromString("0.0015"),
		Close:          decimal.RequireFromString("0.0020"),
		Volume:         decimal.RequireFromString("1000"),
		NumberOfTrades: 100,
	}

	assert.Equal(t, expected, candleStick)
}

func TestBinanceKlineMessage_ToCandleStick_ClosedKline(t *testing.T) {
	// Test with a closed kline (x: true)
	jsonData := `{
		"e": "kline",
		"E": 1638747660000,
		"s": "BTCUSDT",
		"k": {
			"t": 1638747660000,
			"T": 1638747719999,
			"s": "BTCUSDT",
			"i": "5m",
			"f": 100,
			"L": 200,
			"o": "50000.50",
			"c": "50100.25",
			"h": "50200.75",
			"l": "49900.00",
			"v": "150.5",
			"n": 250,
			"x": true,
			"q": "7500000.00",
			"V": "75.25",
			"Q": "3750000.00",
			"B": "123456"
		}
	}`

	var klineMsg BinanceKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1638747660000),
		Broker:         "binance",
		Symbol:         "BTCUSDT",
		Timestamp:      time.UnixMilli(1638747660000),
		Interval:       "5m",
		Open:           decimal.RequireFromString("50000.50"),
		High:           decimal.RequireFromString("50200.75"),
		Low:            decimal.RequireFromString("49900.00"),
		Close:          decimal.RequireFromString("50100.25"),
		Volume:         decimal.RequireFromString("150.5"),
		NumberOfTrades: 250,
	}

	assert.Equal(t, expected, candleStick)
}

func TestBinanceKlineMessage_ToCandleStick_DifferentInterval(t *testing.T) {
	// Test with different interval (1h)
	jsonData := `{
		"e": "kline",
		"E": 1638747660000,
		"s": "ETHUSDT",
		"k": {
			"t": 1638747660000,
			"T": 1638751260000,
			"s": "ETHUSDT",
			"i": "1h",
			"f": 1000,
			"L": 2000,
			"o": "3000.00",
			"c": "3100.50",
			"h": "3150.25",
			"l": "2950.75",
			"v": "500.25",
			"n": 1500,
			"x": true,
			"q": "1500000.00",
			"V": "250.125",
			"Q": "750000.00",
			"B": "654321"
		}
	}`

	var klineMsg BinanceKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1638747660000),
		Broker:         "binance",
		Symbol:         "ETHUSDT",
		Timestamp:      time.UnixMilli(1638747660000),
		Interval:       "1h",
		Open:           decimal.RequireFromString("3000.00"),
		High:           decimal.RequireFromString("3150.25"),
		Low:            decimal.RequireFromString("2950.75"),
		Close:          decimal.RequireFromString("3100.50"),
		Volume:         decimal.RequireFromString("500.25"),
		NumberOfTrades: 1500,
	}

	assert.Equal(t, expected, candleStick)
}

func TestBinanceKlineMessage_parseSymbol(t *testing.T) {
	klineMsg := BinanceKlineMessage{}

	tests := []struct {
		name     string
		symbol   string
		expected string
	}{
		{
			name:     "standard symbol",
			symbol:   "BTCUSDT",
			expected: "BTCUSDT",
		},
		{
			name:     "different symbol",
			symbol:   "ETHUSDT",
			expected: "ETHUSDT",
		},
		{
			name:     "symbol with numbers",
			symbol:   "ADAUSDT",
			expected: "ADAUSDT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseSymbol(tt.symbol)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBinanceKlineMessage_parseInterval(t *testing.T) {
	klineMsg := BinanceKlineMessage{}

	tests := []struct {
		name     string
		interval string
		expected string
	}{
		{
			name:     "1 minute",
			interval: "1m",
			expected: "1m",
		},
		{
			name:     "5 minutes",
			interval: "5m",
			expected: "5m",
		},
		{
			name:     "1 hour",
			interval: "1h",
			expected: "1h",
		},
		{
			name:     "1 day",
			interval: "1d",
			expected: "1d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseInterval(tt.interval)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBinanceKlineMessage_JSONUnmarshal(t *testing.T) {
	// Test JSON unmarshaling with the official example
	jsonData := `{
		"e": "kline",
		"E": 1638747660000,
		"s": "BTCUSDT",
		"k": {
			"t": 1638747660000,
			"T": 1638747719999,
			"s": "BTCUSDT",
			"i": "1m",
			"f": 100,
			"L": 200,
			"o": "0.0010",
			"c": "0.0020",
			"h": "0.0025",
			"l": "0.0015",
			"v": "1000",
			"n": 100,
			"x": false,
			"q": "1.0000",
			"V": "500",
			"Q": "0.500",
			"B": "123456"
		}
	}`

	var klineMsg BinanceKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)

	assert.NoError(t, err)
	assert.Equal(t, "kline", klineMsg.EventType)
	assert.Equal(t, int64(1638747660000), klineMsg.EventTime)
	assert.Equal(t, "BTCUSDT", klineMsg.Symbol)
	assert.Equal(t, "BTCUSDT", klineMsg.Kline.Symbol)
	assert.Equal(t, int64(1638747660000), klineMsg.Kline.OpenTime)
	assert.Equal(t, "1m", klineMsg.Kline.Interval)
	assert.Equal(t, int64(100), klineMsg.Kline.FirstTradeID)
	assert.Equal(t, int64(200), klineMsg.Kline.LastTradeID)
	assert.Equal(t, "0.0010", klineMsg.Kline.OpenPrice)
	assert.Equal(t, "0.0020", klineMsg.Kline.ClosePrice)
	assert.Equal(t, "0.0025", klineMsg.Kline.HighPrice)
	assert.Equal(t, "0.0015", klineMsg.Kline.LowPrice)
	assert.Equal(t, "1000", klineMsg.Kline.Volume)
	assert.Equal(t, int64(100), klineMsg.Kline.NumberOfTrades)
	assert.False(t, klineMsg.Kline.IsClosed)
	assert.Equal(t, "1.0000", klineMsg.Kline.QuoteAssetVolume)
	assert.Equal(t, "500", klineMsg.Kline.TakerBuyBaseVolume)
	assert.Equal(t, "0.500", klineMsg.Kline.TakerBuyQuoteVolume)
	assert.Equal(t, "123456", klineMsg.Kline.Ignore)
}
