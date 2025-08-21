package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSMA_NewSMA(t *testing.T) {
	tests := []struct {
		name        string
		params      SMAParams
		expectError bool
	}{
		{
			name:        "Valid period 20",
			params:      SMAParams{Period: 20},
			expectError: false,
		},
		{
			name:        "Valid period 50",
			params:      SMAParams{Period: 50},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      SMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 200",
			params:      SMAParams{Period: 200},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      SMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      SMAParams{Period: -10},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      SMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sma, err := NewSMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, sma)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, sma)
				assert.Equal(t, tt.params.Period, sma.params.Period)
			}
		})
	}
}
