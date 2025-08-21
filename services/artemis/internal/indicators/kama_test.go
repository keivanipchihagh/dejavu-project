package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKAMA_NewKAMA(t *testing.T) {
	tests := []struct {
		name        string
		params      KAMAParams
		expectError bool
	}{
		{
			name:        "Valid period 10",
			params:      KAMAParams{Period: 10},
			expectError: false,
		},
		{
			name:        "Valid period 14",
			params:      KAMAParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      KAMAParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 20",
			params:      KAMAParams{Period: 20},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      KAMAParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      KAMAParams{Period: -8},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      KAMAParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			kama, err := NewKAMA(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, kama)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, kama)
				assert.Equal(t, tt.params.Period, kama.params.Period)
			}
		})
	}
}
