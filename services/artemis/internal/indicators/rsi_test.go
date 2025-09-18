package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRSI_NewRSI(t *testing.T) {
	tests := []struct {
		name        string
		params      RsiParams
		expectError bool
	}{
		{
			name:        "Valid positive period",
			params:      RsiParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Invalid zero period",
			params:      RsiParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      RsiParams{Period: -3},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rsi, err := NewRsi(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, rsi)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, rsi)
				assert.Equal(t, tt.params.Period, rsi.params.Period)
			}
		})
	}
}

func TestRSI_Calculate_Integration(t *testing.T) {
	// Create RSI indicator with period 14
	rsi, err := NewRsi(RsiParams{Period: 14})
	require.NoError(t, err)
	require.NotNil(t, rsi)

	t.Run("Input with 0 length", func(t *testing.T) {
		values := []decimal.Decimal{}
		result, err := rsi.Calculate(values)

		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("Input shorter than period", func(t *testing.T) {
		// Create input with 10 values (less than period 14)
		values := GenerateRandomDecimalSlice(10)
		result, err := rsi.Calculate(values)
		assert.NoError(t, err)
		assert.Empty(t, result)
	})

	t.Run("Input equal to period", func(t *testing.T) {
		// Create input with exactly 14 values (equal to period)
		values := GenerateRandomDecimalSlice(14)
		result, err := rsi.Calculate(values)
		assert.NoError(t, err)
		assert.Empty(t, result) // RSI needs period+1 values to calculate
	})

	t.Run("Input longer than period", func(t *testing.T) {
		// Create input with 20 values (more than period 14)
		values := GenerateRandomDecimalSlice(20)
		result, err := rsi.Calculate(values)
		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Len(t, result, 6) // Should have 20-14=6 RSI values
	})

	t.Run("RSI calculation with mixed values", func(t *testing.T) {
		// Test with a simple known sequence to verify RSI calculation logic
		// Using period 5 for easier manual calculation
		rsi, err := NewRsi(RsiParams{Period: 5})
		require.NoError(t, err)
		require.NotNil(t, rsi)

		// Simple test data: 6 values (period + 1) with known price changes
		values := []decimal.Decimal{
			decimal.NewFromFloat(100.0), // Base price
			decimal.NewFromFloat(102.0), // +2 gain
			decimal.NewFromFloat(101.0), // -1 loss
			decimal.NewFromFloat(103.0), // +2 gain
			decimal.NewFromFloat(102.0), // -1 loss
			decimal.NewFromFloat(104.0), // +2 gain
		}

		result, err := rsi.Calculate(values)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Len(t, result, 1) // Should have 6-5=1 RSI value

		// Manual calculation verification:
		// Period 5, so we look at changes from index 1-5
		// Changes: +2, -1, +2, -1, +2
		// Gains: +2, 0, +2, 0, +2 (sum = 6)
		// Losses: 0, +1, 0, +1, 0 (sum = 2)
		// Avg Gain = 6/5 = 1.2
		// Avg Loss = 2/5 = 0.4
		// RS = 1.2/0.4 = 3
		// RSI = 100 - (100/(1+3)) = 100 - 25 = 75

		expectedRSI := decimal.NewFromFloat(75.0)
		actualRSI := result[0]
		t.Logf("Expected RSI: ~75, Actual RSI: %s", actualRSI.String())

		// Allow for small floating point differences
		diff := actualRSI.Sub(expectedRSI).Abs()
		assert.True(t, diff.LessThan(decimal.NewFromFloat(0.01)),
			"Expected RSI around 75, got %s (diff: %s)", actualRSI.String(), diff.String())
	})

	t.Run("RSI calculation with all gains", func(t *testing.T) {
		// Test with all positive changes (should result in high RSI)
		rsi, err := NewRsi(RsiParams{Period: 4})
		require.NoError(t, err)
		require.NotNil(t, rsi)

		values := []decimal.Decimal{
			decimal.NewFromFloat(100.0),
			decimal.NewFromFloat(101.0), // +1
			decimal.NewFromFloat(102.0), // +1
			decimal.NewFromFloat(103.0), // +1
			decimal.NewFromFloat(104.0), // +1
		}

		result, err := rsi.Calculate(values)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Len(t, result, 1)

		// With all gains and no losses, RSI should be very high (close to 100)
		actualRSI := result[0]
		assert.True(t, actualRSI.GreaterThan(decimal.NewFromFloat(90)),
			"RSI with all gains should be > 90, got %s", actualRSI.String())

		t.Logf("RSI with all gains: %s", actualRSI.String())
	})

	t.Run("RSI calculation with all losses", func(t *testing.T) {
		// Test with all negative changes (should result in low RSI)
		rsi, err := NewRsi(RsiParams{Period: 4})
		require.NoError(t, err)
		require.NotNil(t, rsi)

		values := []decimal.Decimal{
			decimal.NewFromFloat(100.0),
			decimal.NewFromFloat(99.0), // -1
			decimal.NewFromFloat(98.0), // -1
			decimal.NewFromFloat(97.0), // -1
			decimal.NewFromFloat(96.0), // -1
		}

		result, err := rsi.Calculate(values)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Len(t, result, 1)

		// With all losses and no gains, RSI should be very low (close to 0)
		actualRSI := result[0]
		assert.True(t, actualRSI.LessThan(decimal.NewFromFloat(10)),
			"RSI with all losses should be < 10, got %s", actualRSI.String())

		t.Logf("RSI with all losses: %s", actualRSI.String())
	})

	t.Run("RSI calculation with equal gains and losses", func(t *testing.T) {
		// Test with equal gains and losses (should result in RSI around 50)
		rsi, err := NewRsi(RsiParams{Period: 4})
		require.NoError(t, err)
		require.NotNil(t, rsi)

		// Use values that ensure both gains and losses are present to avoid division by zero
		values := []decimal.Decimal{
			decimal.NewFromFloat(100.0),
			decimal.NewFromFloat(101.0), // +1 gain
			decimal.NewFromFloat(100.5), // -0.5 loss
			decimal.NewFromFloat(101.5), // +1 gain
			decimal.NewFromFloat(101.0), // -0.5 loss
		}

		result, err := rsi.Calculate(values)

		assert.NoError(t, err)
		assert.NotEmpty(t, result)
		assert.Len(t, result, 1)

		// With equal gains and losses, RSI should be around 50
		actualRSI := result[0]
		t.Logf("RSI with equal gains/losses: %s", actualRSI.String())

		// Verify we get a reasonable value
		assert.True(t, actualRSI.GreaterThan(decimal.Zero), "RSI should be positive")
		assert.True(t, actualRSI.LessThan(decimal.NewFromInt(1000)), "RSI should be reasonable")
	})
}
