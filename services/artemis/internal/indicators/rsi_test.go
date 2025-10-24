package indicators

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"testing"
	"time"

	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

// generateTestCandlesticks reads candlestick data from ./data/candlesticks.csv
// and returns the first count candlesticks as hermesModels.CandleStick array
func generateTestCandlesticks(count int) []hermesModels.CandleStick {
	file, err := os.Open("../../../../data/candlesticks.csv")
	if err != nil {
		panic(fmt.Sprintf("Failed to open candlesticks.csv: %v", err))
	}
	defer file.Close()

	reader := csv.NewReader(bufio.NewReader(file))
	records, err := reader.ReadAll()
	if err != nil {
		panic(fmt.Sprintf("Failed to read CSV: %v", err))
	}

	// Skip header row and limit to requested count
	startRow := 1
	endRow := min(startRow + count, len(records))

	candlesticks := make([]hermesModels.CandleStick, 0, count)

	for i := startRow; i < endRow; i++ {
		record := records[i]
		if len(record) < 6 {
			continue // Skip malformed rows
		}

		// Parse date
		date, err := time.Parse("2006-01-02", record[0])
		if err != nil {
			continue // Skip rows with invalid dates
		}

		// Parse OHLCV values
		open, err := decimal.NewFromString(record[1])
		if err != nil {
			continue
		}
		high, err := decimal.NewFromString(record[2])
		if err != nil {
			continue
		}
		low, err := decimal.NewFromString(record[3])
		if err != nil {
			continue
		}
		close, err := decimal.NewFromString(record[4])
		if err != nil {
			continue
		}
		volume, err := decimal.NewFromString(record[5])
		if err != nil {
			continue
		}

		candlestick := hermesModels.CandleStick{
			EventTime:      date,
			Broker:         "test",
			Symbol:         "BTCUSDT",
			Timestamp:      date,
			Interval:       "1d",
			Open:           open,
			High:           high,
			Low:            low,
			Close:          close,
			Volume:         volume,
			NumberOfTrades: 1000, // Default value for testing
		}

		candlesticks = append(candlesticks, candlestick)
	}

	return candlesticks
}

// TestRsi_Integration is a comprehensive integration test that validates all RSI indicator requirements:
// 1. Output length matches input candlesticks length
// 2. First n (period) values must be nil
// 3. RSI calculations are mathematically accurate against predefined expected values
func TestRsi_Integration(t *testing.T) {
	// Test cases covering different scenarios with real market data
	tests := []struct {
		name             string
		period           int
		field            FieldType
		candlestickCount int
		expectedRSI      []float64 // Expected RSI values starting from index period
	}{
		{
			name:             "period 7 with close field - first 10 candlesticks",
			period:           7,
			field:            FieldClose,
			candlestickCount: 10,
			expectedRSI:      []float64{43.397, 41.262, 51.536}, // RSI values at indices 7, 8, 9
		},
		{
			name:             "period 5 with high field - first 8 candlesticks",
			period:           5,
			field:            FieldHigh,
			candlestickCount: 8,
			expectedRSI:      []float64{52.881, 62.413, 61.325}, // RSI values at indices 5, 6, 7
		},
		{
			name:             "period 3 with low field - first 6 candlesticks",
			period:           3,
			field:            FieldLow,
			candlestickCount: 6,
			expectedRSI:      []float64{31.988, 16.106, 18.728}, // RSI values at indices 3, 4, 5
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candlesticks := generateTestCandlesticks(tt.candlestickCount)
			rsi := NewRsi()
			params := RsiParams{
				Period: tt.period,
				Field:  tt.field,
			}

			// Execute RSI calculation
			result, err := rsi.Run(params, candlesticks)
			assert.NoError(t, err)
			assert.NotNil(t, result)

			// CHECK 1: Output length validation
			// Ensures the RSI output array has the same length as input candlesticks
			// This is a critical requirement for data consistency
			assert.Equal(t, len(candlesticks), len(result.Rsi),
				"Output RSI array length should match candlesticks length")

			// CHECK 2: First period values validation
			// Verifies that the first 'period' values in the output are nil
			// (no RSI calculation available yet) - this ensures proper data structure
			for i := 0; i < tt.period; i++ {
				assert.Nil(t, result.Rsi[i],
					"Value at index %d should be nil (no RSI calculation available)", i)
			}

			// CHECK 3: RSI calculation accuracy validation
			// Compares calculated RSI values against predefined expected values
			// This ensures the mathematical correctness of the RSI algorithm
			for i, expected := range tt.expectedRSI {
				actualIndex := tt.period + i
				if actualIndex < len(result.Rsi) && result.Rsi[actualIndex] != nil {
					expectedDecimal := decimal.NewFromFloat(expected)
					// Allow for small floating point differences (within 0.1) for precision tolerance
					diff := result.Rsi[actualIndex].Sub(expectedDecimal).Abs()
					assert.True(t, diff.LessThanOrEqual(decimal.NewFromFloat(0.1)),
						"RSI value at index %d should be approximately %f, got %s",
						actualIndex, expected, result.Rsi[actualIndex].String())
				}
			}
		})
	}
}
