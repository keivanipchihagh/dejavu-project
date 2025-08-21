package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTMA_NewTMA(t *testing.T) {
	tests := []struct {
		name        string
		params      TMAParams
		expectError bool
	}{
		{
			name:        "Valid period 10",
			params:      TMAParams{Period: 10},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      TMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      TMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      TMAParams{Period: -5},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tma, err := NewTMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, tma)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, tma)
				assert.Equal(t, tt.params.Period, tma.params.Period)
			}
		})
	}
}
