package indicators

import (
	"encoding/csv"
	"fmt"
	"os"
	"testing"
	"time"

	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// generateMockCandlesticks reads candlestick data from CSV file
// This helper function can be reused for other indicator tests
func generateMockCandlesticks(count int) []hermesModels.CandleStick {
	// Try different possible paths for the CSV file
	possiblePaths := []string{
		"../../../../data/candlesticks.csv",
	}

	var file *os.File
	var err error

	for _, path := range possiblePaths {
		file, err = os.Open(path)
		if err == nil {
			break
		}
	}

	if err != nil {
		panic(fmt.Sprintf("Failed to open CSV file from any of the attempted paths: %v", err))
	}
	defer file.Close()

	// Create CSV reader
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		panic(fmt.Sprintf("Failed to read CSV file: %v", err))
	}

	// Skip header row and limit to requested count
	dataRows := records[1:] // Skip header
	if len(dataRows) > count {
		dataRows = dataRows[:count]
	}

	candlesticks := make([]hermesModels.CandleStick, len(dataRows))

	for i, record := range dataRows {
		// Parse date
		date, err := time.Parse("2006-01-02", record[0])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse date %s: %v", record[0], err))
		}

		// Parse OHLCV values
		open, err := decimal.NewFromString(record[1])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse open price %s: %v", record[1], err))
		}

		high, err := decimal.NewFromString(record[2])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse high price %s: %v", record[2], err))
		}

		low, err := decimal.NewFromString(record[3])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse low price %s: %v", record[3], err))
		}

		close, err := decimal.NewFromString(record[4])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse close price %s: %v", record[4], err))
		}

		volume, err := decimal.NewFromString(record[5])
		if err != nil {
			panic(fmt.Sprintf("Failed to parse volume %s: %v", record[5], err))
		}

		candlesticks[i] = hermesModels.CandleStick{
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
			NumberOfTrades: int64(1000 + i*100),
		}
	}

	return candlesticks
}

func TestSma_ResultLength(t *testing.T) {
	sma := NewSma()

	tests := []struct {
		name             string
		period           int
		candlestickCount int
	}{
		{
			name:             "period less than candlestick count",
			period:           5,
			candlestickCount: 10,
		},
		{
			name:             "period equal to candlestick count",
			period:           10,
			candlestickCount: 10,
		},
		{
			name:             "period more than candlestick count",
			period:           10,
			candlestickCount: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candlesticks := generateMockCandlesticks(tt.candlestickCount)
			params := SmaParams{
				Period: tt.period,
				Field:  FieldClose,
			}

			result, err := sma.Run(params, candlesticks)

			require.NoError(t, err)
			require.NotNil(t, result)
			assert.Equal(t, tt.candlestickCount, len(result.Sma))
		})
	}
}

func TestSma_IntegrationTest(t *testing.T) {
	indicator := NewSma()
	params := SmaParams{
		Period: 5,
		Field:  FieldClose,
	}

	candlesticks := generateMockCandlesticks(100)
	result, err := indicator.Run(params, candlesticks)

	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify result length - should be same as input
	expectedLength := 100
	assert.Equal(t, expectedLength, len(result.Sma))

	// Calculate ground truth SMA values manually
	groundTruth := make([]decimal.Decimal, len(candlesticks))
	for i := range candlesticks {
		// Determine the start index for the moving average window
		startIndex := i - params.Period + 1
		if startIndex < 0 {
			startIndex = 0
		}
		windowSize := i - startIndex + 1

		// Calculate the sum of the window
		sum := decimal.Zero
		for j := startIndex; j <= i; j++ {
			sum = sum.Add(candlesticks[j].Close)
		}

		// Calculate the average
		groundTruth[i] = sum.Div(decimal.NewFromInt(int64(windowSize)))
	}

	// Verify each SMA value matches ground truth
	for i, expectedSMA := range groundTruth {
		actualSMA := result.Sma[i]
		assert.True(t, actualSMA.Equal(expectedSMA),
			"SMA at index %d should be %s, got %s", i, expectedSMA.String(), actualSMA.String())
	}

	// Additional verification: Check specific known values
	// First SMA should be the first close price
	expectedFirstSMA := candlesticks[0].Close
	assert.True(t, result.Sma[0].Equal(expectedFirstSMA),
		"First SMA should be %s, got %s", expectedFirstSMA.String(), result.Sma[0].String())

	// Second SMA should be average of first 2 close prices
	expectedSecondSMA := candlesticks[0].Close.Add(candlesticks[1].Close).Div(decimal.NewFromInt(2))
	assert.True(t, result.Sma[1].Equal(expectedSecondSMA),
		"Second SMA should be %s, got %s", expectedSecondSMA.String(), result.Sma[1].String())

	// Fifth SMA should be average of first 5 close prices
	sum := decimal.Zero
	for i := 0; i < 5; i++ {
		sum = sum.Add(candlesticks[i].Close)
	}
	expectedFifthSMA := sum.Div(decimal.NewFromInt(5))
	assert.True(t, result.Sma[4].Equal(expectedFifthSMA),
		"Fifth SMA should be %s, got %s", expectedFifthSMA.String(), result.Sma[4].String())

	// Verify all SMA values are positive
	for i, smaValue := range result.Sma {
		assert.True(t, smaValue.GreaterThan(decimal.Zero),
			"SMA value at index %d should be positive, got %s", i, smaValue.String())
	}
}
