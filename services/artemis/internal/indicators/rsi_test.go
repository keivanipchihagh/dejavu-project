package indicators

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"github.com/stretchr/testify/assert"
)

func TestRsi(t *testing.T) {
	rsi := NewRsi()
	rsi.Run(utils.FieldType("close"), []models.CandleStick{
		{Close: 100},
	})
}

func TestRsi_CalculateRSI(t *testing.T) {
	tests := []struct {
		name     string
		avgGain  float64
		avgLoss  float64
		rsiValue float64
	}{
		{name: "normal case", avgGain: 1.0, avgLoss: 0.5, rsiValue: 66.66666666666666},
		{name: "zero gain", avgGain: 0.0, avgLoss: 1.0, rsiValue: 0.0},
		{name: "zero loss", avgGain: 1.0, avgLoss: 0.0, rsiValue: 100.0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rsiValue := calculateRSI(test.avgGain, test.avgLoss)
			assert.Equal(t, test.rsiValue, rsiValue)
		})
	}
}

func TestRsi_CalculateGains(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		expected []float64
	}{
		{name: "empty list", values: []float64{}, expected: []float64{}},
		{name: "list with one value", values: []float64{100}, expected: []float64{}},
		{name: "list with two values", values: []float64{100, 105}, expected: []float64{5}},
		{name: "several values all gains", values: []float64{100, 101, 102, 103, 104}, expected: []float64{1, 1, 1, 1}},
		{name: "several values mixed gains and losses", values: []float64{10, 15, 12, 20}, expected: []float64{5, 0, 8}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := CalculateGains(test.values)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRsi_CalculateLosses(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		expected []float64
	}{
		{name: "empty list", values: []float64{}, expected: []float64{}},
		{name: "list with one value", values: []float64{100}, expected: []float64{}},
		{name: "list with two values", values: []float64{100, 95}, expected: []float64{5}},
		{name: "several values all losses", values: []float64{100, 99, 98, 97, 96}, expected: []float64{1, 1, 1, 1}},
		{name: "several values mixed gains and losses", values: []float64{10, 5, 8, 2}, expected: []float64{5, 0, 6}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := CalculateLosses(test.values)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestRsi_RunTyped(t *testing.T) {
	tests := []struct {
		name         string
		candlesticks []models.CandleStick
		period       int
		field        utils.FieldType
		expectedRsi  []float64
	}{
		{
			name: "14 period RSI with 20 candlesticks",
			candlesticks: []models.CandleStick{
				{Close: 44.0}, {Close: 44.5}, {Close: 45.0}, {Close: 45.5},
				{Close: 45.0}, {Close: 44.0}, {Close: 44.5}, {Close: 45.0},
				{Close: 46.0}, {Close: 47.0}, {Close: 46.5}, {Close: 46.0},
				{Close: 45.5}, {Close: 45.0}, {Close: 44.5}, {Close: 45.0},
				{Close: 45.5}, {Close: 46.0}, {Close: 46.5}, {Close: 47.0},
			},
			period:      14,
			field:       "close",
			expectedRsi: []float64{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 52.94, 55.74, 58.41, 60.95, 63.35, 65.63},
		},
		{
			name: "5 period RSI with 10 candlesticks",
			candlesticks: []models.CandleStick{
				{Close: 100.0}, {Close: 102.0}, {Close: 101.0}, {Close: 103.0},
				{Close: 105.0}, {Close: 104.0}, {Close: 106.0}, {Close: 108.0},
				{Close: 107.0}, {Close: 109.0},
			},
			period:      5,
			field:       "close",
			expectedRsi: []float64{0, 0, 0, 0, 0, 75.0, 80.95, 85.32, 74.62, 80.68},
		},
		{
			name: "3 period RSI with 8 candlesticks using high prices",
			candlesticks: []models.CandleStick{
				{High: 50.0}, {High: 51.0}, {High: 49.0}, {High: 52.0},
				{High: 53.0}, {High: 51.0}, {High: 54.0}, {High: 55.0},
			},
			period:      3,
			field:       "high",
			expectedRsi: []float64{0, 0, 0, 66.67, 73.33, 45.83, 70.62, 76.09},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rsi := NewRsi()
			parameters := RsiParameters{
				Period: test.period,
				Field:  test.field,
			}
			output, err := rsi.RunTyped(parameters, test.candlesticks)
			assert.NoError(t, err)
			assert.NotNil(t, output)

			// Compare RSI values with tolerance for floating point precision
			for i, expected := range test.expectedRsi {
				assert.InDelta(t, expected, output.Rsi[i], 0.01,
					"RSI mismatch at index %d", i)
			}
		})
	}
}
