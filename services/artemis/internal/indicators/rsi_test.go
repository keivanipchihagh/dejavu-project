package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRSI_NewRSI(t *testing.T) {
	tests := []struct {
		name        string
		params      RSIParams
		expectError bool
	}{
		{
			name:        "Valid period 14",
			params:      RSIParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Valid period 21",
			params:      RSIParams{Period: 21},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      RSIParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 7",
			params:      RSIParams{Period: 7},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      RSIParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      RSIParams{Period: -14},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      RSIParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rsi, err := NewRSI(tt.params)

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
