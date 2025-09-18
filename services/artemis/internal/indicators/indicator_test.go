package indicators

import (
	"math/rand/v2"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestIndicator_calculateChanges(t *testing.T) {
	tests := []struct {
		name     string
		values   []decimal.Decimal
		expected []decimal.Decimal
	}{
		{
			name:     "empty slice",
			values:   []decimal.Decimal{},
			expected: []decimal.Decimal{},
		},
		{
			name:     "single value",
			values:   []decimal.Decimal{decimal.NewFromFloat(10.5)},
			expected: []decimal.Decimal{},
		},
		{
			name: "two values - increasing",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.0),
			},
		},
		{
			name: "two values - decreasing",
			values: []decimal.Decimal{
				decimal.NewFromFloat(20.0),
				decimal.NewFromFloat(12.0),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(-8.0),
			},
		},
		{
			name: "multiple values - mixed changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0),
				decimal.NewFromFloat(12.0),
				decimal.NewFromFloat(18.0),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.0),
				decimal.NewFromFloat(-3.0),
				decimal.NewFromFloat(6.0),
			},
		},
		{
			name: "values with decimals",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.25),
				decimal.NewFromFloat(15.75),
				decimal.NewFromFloat(12.50),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.5),
				decimal.NewFromFloat(-3.25),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ind := &indicator{}
			result := ind.calculateChanges(tt.values)
			assert.Equal(t, len(tt.expected), len(result))
			for i, expected := range tt.expected {
				assert.True(t, expected.Equal(result[i]), "Expected %s, got %s at index %d", expected.String(), result[i].String(), i)
			}
		})
	}
}

func TestIndicator_calculateGains(t *testing.T) {
	tests := []struct {
		name     string
		values   []decimal.Decimal
		expected []decimal.Decimal
	}{
		{
			name:     "empty slice",
			values:   []decimal.Decimal{},
			expected: []decimal.Decimal{},
		},
		{
			name:     "single value",
			values:   []decimal.Decimal{decimal.NewFromFloat(10.5)},
			expected: []decimal.Decimal{},
		},
		{
			name: "all positive changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0),
				decimal.NewFromFloat(20.0),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.0),
				decimal.NewFromFloat(5.0),
			},
		},
		{
			name: "all negative changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(20.0),
				decimal.NewFromFloat(15.0),
				decimal.NewFromFloat(10.0),
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.Zero,
			},
		},
		{
			name: "mixed changes - positive and negative",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0), // +5
				decimal.NewFromFloat(12.0), // -3
				decimal.NewFromFloat(18.0), // +6
				decimal.NewFromFloat(16.0), // -2
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.0),
				decimal.Zero,
				decimal.NewFromFloat(6.0),
				decimal.Zero,
			},
		},
		{
			name: "zero changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(10.0),
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.Zero,
			},
		},
		{
			name: "values with decimals",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.25),
				decimal.NewFromFloat(15.75), // +5.5
				decimal.NewFromFloat(12.50), // -3.25
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.5),
				decimal.Zero,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ind := &indicator{}
			result := ind.calculateGains(tt.values)
			assert.Equal(t, len(tt.expected), len(result))
			for i, expected := range tt.expected {
				assert.True(t, expected.Equal(result[i]), "Expected %s, got %s at index %d", expected.String(), result[i].String(), i)
			}
		})
	}
}

func TestIndicator_calculateLosses(t *testing.T) {
	tests := []struct {
		name     string
		values   []decimal.Decimal
		expected []decimal.Decimal
	}{
		{
			name:     "empty slice",
			values:   []decimal.Decimal{},
			expected: []decimal.Decimal{},
		},
		{
			name:     "single value",
			values:   []decimal.Decimal{decimal.NewFromFloat(10.5)},
			expected: []decimal.Decimal{},
		},
		{
			name: "all negative changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(20.0),
				decimal.NewFromFloat(15.0),
				decimal.NewFromFloat(10.0),
			},
			expected: []decimal.Decimal{
				decimal.NewFromFloat(5.0),
				decimal.NewFromFloat(5.0),
			},
		},
		{
			name: "all positive changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0),
				decimal.NewFromFloat(20.0),
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.Zero,
			},
		},
		{
			name: "mixed changes - positive and negative",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(15.0), // +5 -> 0
				decimal.NewFromFloat(12.0), // -3 -> 3
				decimal.NewFromFloat(18.0), // +6 -> 0
				decimal.NewFromFloat(16.0), // -2 -> 2
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.NewFromFloat(3.0),
				decimal.Zero,
				decimal.NewFromFloat(2.0),
			},
		},
		{
			name: "zero changes",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(10.0),
				decimal.NewFromFloat(10.0),
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.Zero,
			},
		},
		{
			name: "values with decimals",
			values: []decimal.Decimal{
				decimal.NewFromFloat(10.25),
				decimal.NewFromFloat(15.75), // +5.5 -> 0
				decimal.NewFromFloat(12.50), // -3.25 -> 3.25
			},
			expected: []decimal.Decimal{
				decimal.Zero,
				decimal.NewFromFloat(3.25),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ind := &indicator{}
			result := ind.calculateLosses(tt.values)
			assert.Equal(t, len(tt.expected), len(result))
			for i, expected := range tt.expected {
				assert.True(t, expected.Equal(result[i]), "Expected %s, got %s at index %d", expected.String(), result[i].String(), i)
			}
		})
	}
}

// GenerateRandomDecimalSlice generates a slice of random decimal.Decimal values
func GenerateRandomDecimalSlice(length int) []decimal.Decimal {
	values := make([]decimal.Decimal, length)
	for i := range values {
		values[i] = decimal.NewFromFloat(rand.Float64())
	}
	return values
}
