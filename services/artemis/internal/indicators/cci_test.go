package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCCI_NewCCI(t *testing.T) {
	tests := []struct {
		name        string
		params      CCIParams
		expectError bool
	}{
		{
			name:        "Valid period 14",
			params:      CCIParams{Period: 14},
			expectError: false,
		},
		{
			name:        "Valid period 20",
			params:      CCIParams{Period: 20},
			expectError: false,
		},
		{
			name:        "Valid period 1",
			params:      CCIParams{Period: 1},
			expectError: false,
		},
		{
			name:        "Valid period 50",
			params:      CCIParams{Period: 50},
			expectError: false,
		},
		{
			name:        "Invalid period 0",
			params:      CCIParams{Period: 0},
			expectError: true,
		},
		{
			name:        "Invalid negative period",
			params:      CCIParams{Period: -10},
			expectError: true,
		},
		{
			name:        "Invalid negative period -1",
			params:      CCIParams{Period: -1},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cci, err := NewCCI(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, cci)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, cci)
				assert.Equal(t, tt.params.Period, cci.params.Period)
			}
		})
	}
}
