package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestATR_NewATR(t *testing.T) {
	tests := []struct {
		name        string
		params      ATRParams
		expectError bool
	}{
		{
			name:        "Valid period 14",
			params:      ATRParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      ATRParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 20",
			params:      ATRParams{Period: 20},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      ATRParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      ATRParams{Period: -5},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			atr, err := NewATR(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, atr)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, atr)
				assert.Equal(t, tt.params.Period, atr.params.Period)
			}
		})
	}
}
