package kline

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestBybitKlineMessage_ToCandleStick(t *testing.T) {
	// Test data based on the official Bybit example
	jsonData := `{
		"topic": "kline.5.BTCUSDT",
		"data": [
			{
				"start": 1672324800000,
				"end": 1672325099999,
				"interval": "5",
				"open": "16649.5",
				"close": "16677",
				"high": "16677",
				"low": "16608",
				"volume": "2.081",
				"turnover": "34666.4005",
				"confirm": false,
				"timestamp": 1672324988882
			}
		],
		"ts": 1672324988882,
		"type": "snapshot"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	// Convert to CandleStick
	candleStick := klineMsg.ToCandleStick()

	// Verify the conversion
	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1672324988882),
		Broker:         "bybit",
		Symbol:         "BTCUSDT",
		Timestamp:      time.UnixMilli(1672324800000),
		Interval:       "5m",
		Open:           decimal.RequireFromString("16649.5"),
		High:           decimal.RequireFromString("16677"),
		Low:            decimal.RequireFromString("16608"),
		Close:          decimal.RequireFromString("16677"),
		Volume:         decimal.RequireFromString("2.081"),
		NumberOfTrades: 0, // Bybit doesn't provide this field
	}

	assert.Equal(t, expected, candleStick)
}

func TestBybitKlineMessage_ToCandleStick_ConfirmedKline(t *testing.T) {
	// Test with a confirmed kline (confirm: true)
	jsonData := `{
		"topic": "kline.15.ETHUSDT",
		"data": [
			{
				"start": 1672324800000,
				"end": 1672325099999,
				"interval": "15",
				"open": "1200.50",
				"close": "1250.75",
				"high": "1280.25",
				"low": "1190.00",
				"volume": "150.25",
				"turnover": "187500.00",
				"confirm": true,
				"timestamp": 1672324988882
			}
		],
		"ts": 1672324988882,
		"type": "snapshot"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1672324988882),
		Broker:         "bybit",
		Symbol:         "ETHUSDT",
		Timestamp:      time.UnixMilli(1672324800000),
		Interval:       "15m",
		Open:           decimal.RequireFromString("1200.50"),
		High:           decimal.RequireFromString("1280.25"),
		Low:            decimal.RequireFromString("1190.00"),
		Close:          decimal.RequireFromString("1250.75"),
		Volume:         decimal.RequireFromString("150.25"),
		NumberOfTrades: 0, // Bybit doesn't provide this field
	}

	assert.Equal(t, expected, candleStick)
}

func TestBybitKlineMessage_ToCandleStick_DifferentInterval(t *testing.T) {
	// Test with different interval (1 hour)
	jsonData := `{
		"topic": "kline.60.ADAUSDT",
		"data": [
			{
				"start": 1672324800000,
				"end": 1672328399999,
				"interval": "60",
				"open": "0.450",
				"close": "0.475",
				"high": "0.480",
				"low": "0.445",
				"volume": "50000.5",
				"turnover": "23500.00",
				"confirm": true,
				"timestamp": 1672324988882
			}
		],
		"ts": 1672324988882,
		"type": "delta"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1672324988882),
		Broker:         "bybit",
		Symbol:         "ADAUSDT",
		Timestamp:      time.UnixMilli(1672324800000),
		Interval:       "60m",
		Open:           decimal.RequireFromString("0.450"),
		High:           decimal.RequireFromString("0.480"),
		Low:            decimal.RequireFromString("0.445"),
		Close:          decimal.RequireFromString("0.475"),
		Volume:         decimal.RequireFromString("50000.5"),
		NumberOfTrades: 0, // Bybit doesn't provide this field
	}

	assert.Equal(t, expected, candleStick)
}

func TestBybitKlineMessage_parseSymbol(t *testing.T) {
	klineMsg := BybitKlineMessage{}

	tests := []struct {
		name     string
		topic    string
		expected string
	}{
		{
			name:     "standard symbol",
			topic:    "kline.5.BTCUSDT",
			expected: "BTCUSDT",
		},
		{
			name:     "different interval",
			topic:    "kline.15.ETHUSDT",
			expected: "ETHUSDT",
		},
		{
			name:     "1 hour interval",
			topic:    "kline.60.ADAUSDT",
			expected: "ADAUSDT",
		},
		{
			name:     "1 day interval",
			topic:    "kline.1440.DOGEUSDT",
			expected: "DOGEUSDT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseSymbol(tt.topic)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBybitKlineMessage_parseInterval(t *testing.T) {
	klineMsg := BybitKlineMessage{}

	tests := []struct {
		name     string
		interval string
		expected string
	}{
		{
			name:     "1 minute",
			interval: "1",
			expected: "1m",
		},
		{
			name:     "5 minutes",
			interval: "5",
			expected: "5m",
		},
		{
			name:     "15 minutes",
			interval: "15",
			expected: "15m",
		},
		{
			name:     "1 hour",
			interval: "60",
			expected: "60m",
		},
		{
			name:     "4 hours",
			interval: "240",
			expected: "240m",
		},
		{
			name:     "1 day",
			interval: "1440",
			expected: "1440m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := klineMsg.parseInterval(tt.interval)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBybitKlineMessage_JSONUnmarshal(t *testing.T) {
	// Test JSON unmarshaling with the official example
	jsonData := `{
		"topic": "kline.5.BTCUSDT",
		"data": [
			{
				"start": 1672324800000,
				"end": 1672325099999,
				"interval": "5",
				"open": "16649.5",
				"close": "16677",
				"high": "16677",
				"low": "16608",
				"volume": "2.081",
				"turnover": "34666.4005",
				"confirm": false,
				"timestamp": 1672324988882
			}
		],
		"ts": 1672324988882,
		"type": "snapshot"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)

	assert.NoError(t, err)
	assert.Equal(t, "kline.5.BTCUSDT", klineMsg.Topic)
	assert.Len(t, klineMsg.Data, 1)
	assert.Equal(t, int64(1672324800000), klineMsg.Data[0].Start)
	assert.Equal(t, int64(1672325099999), klineMsg.Data[0].End)
	assert.Equal(t, "5", klineMsg.Data[0].Interval)
	assert.Equal(t, "16649.5", klineMsg.Data[0].Open)
	assert.Equal(t, "16677", klineMsg.Data[0].Close)
	assert.Equal(t, "16677", klineMsg.Data[0].High)
	assert.Equal(t, "16608", klineMsg.Data[0].Low)
	assert.Equal(t, "2.081", klineMsg.Data[0].Volume)
	assert.Equal(t, "34666.4005", klineMsg.Data[0].Turnover)
	assert.False(t, klineMsg.Data[0].Confirm)
	assert.Equal(t, int64(1672324988882), klineMsg.Data[0].Timestamp)
	assert.Equal(t, int64(1672324988882), klineMsg.TS)
	assert.Equal(t, "snapshot", klineMsg.Type)
}

func TestBybitKlineMessage_EmptyDataArray(t *testing.T) {
	// Test with empty data array
	jsonData := `{
		"topic": "kline.5.BTCUSDT",
		"data": [],
		"ts": 1672324988882,
		"type": "snapshot"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	// This should panic or return empty CandleStick
	assert.Panics(t, func() {
		klineMsg.ToCandleStick()
	})
}

func TestBybitKlineMessage_MultipleDataEntries(t *testing.T) {
	// Test with multiple data entries (should use the first one)
	jsonData := `{
		"topic": "kline.5.BTCUSDT",
		"data": [
			{
				"start": 1672324800000,
				"end": 1672325099999,
				"interval": "5",
				"open": "16649.5",
				"close": "16677",
				"high": "16677",
				"low": "16608",
				"volume": "2.081",
				"turnover": "34666.4005",
				"confirm": false,
				"timestamp": 1672324988882
			},
			{
				"start": 1672325100000,
				"end": 1672325399999,
				"interval": "5",
				"open": "16677",
				"close": "16700",
				"high": "16710",
				"low": "16670",
				"volume": "1.5",
				"turnover": "25000.00",
				"confirm": true,
				"timestamp": 1672325288882
			}
		],
		"ts": 1672324988882,
		"type": "snapshot"
	}`

	var klineMsg BybitKlineMessage
	err := json.Unmarshal([]byte(jsonData), &klineMsg)
	assert.NoError(t, err)

	candleStick := klineMsg.ToCandleStick()

	// Should use the first data entry
	expected := models.CandleStick{
		EventTime:      time.UnixMilli(1672324988882),
		Broker:         "bybit",
		Symbol:         "BTCUSDT",
		Timestamp:      time.UnixMilli(1672324800000),
		Interval:       "5m",
		Open:           decimal.RequireFromString("16649.5"),
		High:           decimal.RequireFromString("16677"),
		Low:            decimal.RequireFromString("16608"),
		Close:          decimal.RequireFromString("16677"),
		Volume:         decimal.RequireFromString("2.081"),
		NumberOfTrades: 0,
	}

	assert.Equal(t, expected, candleStick)
}
