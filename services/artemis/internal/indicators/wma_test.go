package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWMA_NewWMA(t *testing.T) {
	tests := []struct {
		name        string
		params      WMAParams
		expectError bool
	}{
		{
			name:        "Valid period 10",
			params:      WMAParams{Period: 10},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      WMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      WMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      WMAParams{Period: -5},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wma, err := NewWMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, wma)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, wma)
				assert.Equal(t, tt.params.Period, wma.params.Period)
			}
		})
	}
}
