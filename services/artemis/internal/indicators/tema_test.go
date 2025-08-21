package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTEMA_NewTEMA(t *testing.T) {
	tests := []struct {
		name        string
		params      TEMAParams
		expectError bool
	}{
		{
			name:        "Valid period 10",
			params:      TEMAParams{Period: 10},
			expectError: false,
		},
		{
			name:        "Valid period 12",
			params:      TEMAParams{Period: 12},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      TEMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 21",
			params:      TEMAParams{Period: 21},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      TEMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      TEMAParams{Period: -7},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      TEMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tema, err := NewTEMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, tema)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, tema)
				assert.Equal(t, tt.params.Period, tema.params.Period)
			}
		})
	}
}
