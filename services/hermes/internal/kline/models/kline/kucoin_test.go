package kline

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestKucoinKlineMessage_ToCandleStick(t *testing.T) {
	// Test data based on the official KuCoin example
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:BTC-USDT_1hour",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "BTC-USDT",
			"candles": [
				"1589968800",
				"9786.9",
				"9740.8",
				"9806.1",
				"9732",
				"27.45649579",
				"268280.09830877"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	// Convert to CandleStick
	candleStick := klineMsg.ToCandleStick()

	// Verify the conversion
	expected := models.CandleStick{
		EventTime:      time.UnixMicro(1589970010253), // Convert from microseconds to milliseconds
		Broker:         "kucoin",
		Symbol:         "btcusdt",                     // Converted to lowercase and hyphens removed
		Timestamp:      time.UnixMilli(1589968800000), // Convert from seconds to milliseconds
		Interval:       "1h",
		Open:           decimal.RequireFromString("9786.9"),
		High:           decimal.RequireFromString("9806.1"),
		Low:            decimal.RequireFromString("9732"),
		Close:          decimal.RequireFromString("9740.8"),
		Volume:         decimal.RequireFromString("27.45649579"),
		NumberOfTrades: 0, // KuCoin doesn't provide this field
	}

	assert.Equal(t, expected, candleStick)
}

func TestKucoinKlineMessage_ToCandleStick_DifferentInterval(t *testing.T) {
	// Test with different interval (5 minutes)
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:ETH-USDT_5min",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "ETH-USDT",
			"candles": [
				"1589968800",
				"3000.50",
				"3050.25",
				"3080.75",
				"2990.00",
				"150.25",
				"450000.00"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMicro(1589970010253),
		Broker:         "kucoin",
		Symbol:         "ethusdt", // Converted to lowercase and hyphens removed
		Timestamp:      time.UnixMilli(1589968800000),
		Interval:       "5m",
		Open:           decimal.RequireFromString("3000.50"),
		High:           decimal.RequireFromString("3080.75"),
		Low:            decimal.RequireFromString("2990.00"),
		Close:          decimal.RequireFromString("3050.25"),
		Volume:         decimal.RequireFromString("150.25"),
		NumberOfTrades: 0,
	}

	assert.Equal(t, expected, candleStick)
}

func TestKucoinKlineMessage_ToCandleStick_DayInterval(t *testing.T) {
	// Test with 1 day interval
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:ADA-USDT_1day",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "ADA-USDT",
			"candles": [
				"1589968800",
				"0.450",
				"0.475",
				"0.480",
				"0.445",
				"50000.5",
				"23500.00"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMicro(1589970010253),
		Broker:         "kucoin",
		Symbol:         "adausdt", // Converted to lowercase and hyphens removed
		Timestamp:      time.UnixMilli(1589968800000),
		Interval:       "1d",
		Open:           decimal.RequireFromString("0.450"),
		High:           decimal.RequireFromString("0.480"),
		Low:            decimal.RequireFromString("0.445"),
		Close:          decimal.RequireFromString("0.475"),
		Volume:         decimal.RequireFromString("50000.5"),
		NumberOfTrades: 0,
	}

	assert.Equal(t, expected, candleStick)
}

func TestKucoinKlineMessage_ToCandleStick_InsufficientCandles(t *testing.T) {
	// Test with insufficient candles array (less than 7 elements)
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:BTC-USDT_1hour",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "BTC-USDT",
			"candles": [
				"1589968800",
				"9786.9",
				"9740.8"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	// Should return empty CandleStick when insufficient data
	expected := models.CandleStick{}
	assert.Equal(t, expected, candleStick)
}

func TestKucoinKlineMessage_parseSymbol(t *testing.T) {
	klineMsg := KucoinKlineMessage{}

	tests := []struct {
		name     string
		topic    string
		expected string
	}{
		{
			name:     "standard symbol",
			topic:    "/market/candles:BTC-USDT_1hour",
			expected: "btcusdt",
		},
		{
			name:     "different interval",
			topic:    "/market/candles:ETH-USDT_5min",
			expected: "ethusdt",
		},
		{
			name:     "1 day interval",
			topic:    "/market/candles:ADA-USDT_1day",
			expected: "adausdt",
		},
		{
			name:     "15 minute interval",
			topic:    "/market/candles:DOGE-USDT_15min",
			expected: "dogeusdt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseSymbol(tt.topic)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestKucoinKlineMessage_parseInterval(t *testing.T) {
	klineMsg := KucoinKlineMessage{}

	tests := []struct {
		name     string
		topic    string
		expected string
	}{
		{
			name:     "1 minute",
			topic:    "/market/candles:BTC-USDT_1min",
			expected: "1m",
		},
		{
			name:     "5 minutes",
			topic:    "/market/candles:BTC-USDT_5min",
			expected: "5m",
		},
		{
			name:     "15 minutes",
			topic:    "/market/candles:BTC-USDT_15min",
			expected: "15m",
		},
		{
			name:     "1 hour",
			topic:    "/market/candles:BTC-USDT_1hour",
			expected: "1h",
		},
		{
			name:     "4 hours",
			topic:    "/market/candles:BTC-USDT_4hour",
			expected: "4h",
		},
		{
			name:     "1 day",
			topic:    "/market/candles:BTC-USDT_1day",
			expected: "1d",
		},
		{
			name:     "1 week",
			topic:    "/market/candles:BTC-USDT_1week",
			expected: "1week",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseInterval(tt.topic)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestKucoinKlineMessage_JSONUnmarshal(t *testing.T) {
	// Test JSON unmarshaling with the official example
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:BTC-USDT_1hour",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "BTC-USDT",
			"candles": [
				"1589968800",
				"9786.9",
				"9740.8",
				"9806.1",
				"9732",
				"27.45649579",
				"268280.09830877"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)

	assert.NoError(t, err)
	assert.Equal(t, "message", klineMsg.Type)
	assert.Equal(t, "/market/candles:BTC-USDT_1hour", klineMsg.Topic)
	assert.Equal(t, "trade.candles.update", klineMsg.Subject)
	assert.Equal(t, "BTC-USDT", klineMsg.Data.Symbol)
	assert.Len(t, klineMsg.Data.Candles, 7)
	assert.Equal(t, "1589968800", klineMsg.Data.Candles[0])
	assert.Equal(t, "9786.9", klineMsg.Data.Candles[1])
	assert.Equal(t, "9740.8", klineMsg.Data.Candles[2])
	assert.Equal(t, "9806.1", klineMsg.Data.Candles[3])
	assert.Equal(t, "9732", klineMsg.Data.Candles[4])
	assert.Equal(t, "27.45649579", klineMsg.Data.Candles[5])
	assert.Equal(t, "268280.09830877", klineMsg.Data.Candles[6])
	assert.Equal(t, int64(1589970010253893337), klineMsg.Data.Time)
}

func TestKucoinKlineMessage_CandleDataMapping(t *testing.T) {
	// Test that candle data is correctly mapped according to KuCoin's format:
	// [0] = start time, [1] = open, [2] = close, [3] = high, [4] = low, [5] = volume, [6] = amount
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:BTC-USDT_1hour",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "BTC-USDT",
			"candles": [
				"1589968800",
				"100.0",
				"200.0",
				"300.0",
				"50.0",
				"1000.0",
				"150000.0"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	// Verify the mapping is correct
	assert.Equal(t, decimal.RequireFromString("100.0"), candleStick.Open)    // candles[1]
	assert.Equal(t, decimal.RequireFromString("200.0"), candleStick.Close)   // candles[2]
	assert.Equal(t, decimal.RequireFromString("300.0"), candleStick.High)    // candles[3]
	assert.Equal(t, decimal.RequireFromString("50.0"), candleStick.Low)      // candles[4]
	assert.Equal(t, decimal.RequireFromString("1000.0"), candleStick.Volume) // candles[5]
}

func TestKucoinKlineMessage_EdgeCases(t *testing.T) {
	// Test edge cases with very small numbers and large numbers
	jsonData := `{
		"type": "message",
		"topic": "/market/candles:DOGE-USDT_1min",
		"subject": "trade.candles.update",
		"data": {
			"symbol": "DOGE-USDT",
			"candles": [
				"1589968800",
				"0.00000001",
				"0.00000002",
				"0.00000003",
				"0.00000001",
				"999999999.99999999",
				"0.00000001"
			],
			"time": 1589970010253893337
		}
	}`

	var klineMsg KucoinKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMicro(1589970010253),
		Broker:         "kucoin",
		Symbol:         "dogeusdt", // Converted to lowercase and hyphens removed
		Timestamp:      time.UnixMilli(1589968800000),
		Interval:       "1m",
		Open:           decimal.RequireFromString("0.00000001"),
		High:           decimal.RequireFromString("0.00000003"),
		Low:            decimal.RequireFromString("0.00000001"),
		Close:          decimal.RequireFromString("0.00000002"),
		Volume:         decimal.RequireFromString("999999999.99999999"),
		NumberOfTrades: 0,
	}

	assert.Equal(t, expected, candleStick)
}
