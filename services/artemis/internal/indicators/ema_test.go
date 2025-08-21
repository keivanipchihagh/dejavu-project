package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEMA_NewEMA(t *testing.T) {
	tests := []struct {
		name        string
		params      EMAParams
		expectError bool
	}{
		{
			name:        "Valid period 12",
			params:      EMAParams{Period: 12},
			expectError: false,
		},
		{
			name:        "Valid period 26",
			params:      EMAParams{Period: 26},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      EMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 50",
			params:      EMAParams{Period: 50},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      EMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      EMAParams{Period: -10},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      EMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ema, err := NewEMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, ema)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, ema)
				assert.Equal(t, tt.params.Period, ema.params.Period)
			}
		})
	}
}
