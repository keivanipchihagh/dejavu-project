package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDEMA_NewDEMA(t *testing.T) {
	tests := []struct {
		name        string
		params      DEMAParams
		expectError bool
	}{
		{
			name:        "Valid period 10",
			params:      DEMAParams{Period: 10},
			expectError: false,
		},
		{
			name:        "Valid period 12",
			params:      DEMAParams{Period: 12},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      DEMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 20",
			params:      DEMAParams{Period: 20},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      DEMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      DEMAParams{Period: -5},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      DEMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dema, err := NewDEMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, dema)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, dema)
				assert.Equal(t, tt.params.Period, dema.params.Period)
			}
		})
	}
}
