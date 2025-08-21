package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHMA_NewHMA(t *testing.T) {
	tests := []struct {
		name        string
		params      HMAParams
		expectError bool
	}{
		{
			name:        "Valid period 14",
			params:      HMAParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Valid period 21",
			params:      HMAParams{Period: 21},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      HMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 9",
			params:      HMAParams{Period: 9},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      HMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      HMAParams{Period: -7},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      HMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hma, err := NewHMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, hma)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, hma)
				assert.Equal(t, tt.params.Period, hma.params.Period)
			}
		})
	}
}
