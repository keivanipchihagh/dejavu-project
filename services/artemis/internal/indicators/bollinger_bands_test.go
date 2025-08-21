package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBollingerBands_NewBollingerBands(t *testing.T) {
	tests := []struct {
		name        string
		params      BollingerBandsParams
		expectError bool
	}{
		{
			name: "Valid period 20, stddev 2.0",
			params: BollingerBandsParams{
				Period: 20,
				StdDev: 2.0,
			},
			expectError: false,
		},
		{
			name: "Valid period 14, stddev 1.5",
			params: BollingerBandsParams{
				Period: 14,
				StdDev: 1.5,
			},
			expectError: false,
		},
		{
			name: "Valid period 1, stddev 1.0",
			params: BollingerBandsParams{
				Period: 1,
				StdDev: 1.0,
			},
			expectError: false,
		},
		{
			name: "Invalid period 0",
			params: BollingerBandsParams{
				Period: 0,
				StdDev: 2.0,
			},
			expectError: true,
		},
		{
			name: "Invalid negative period",
			params: BollingerBandsParams{
				Period: -5,
				StdDev: 2.0,
			},
			expectError: true,
		},
		{
			name: "Invalid stddev 0",
			params: BollingerBandsParams{
				Period: 20,
				StdDev: 0.0,
			},
			expectError: true,
		},
		{
			name: "Invalid negative stddev",
			params: BollingerBandsParams{
				Period: 20,
				StdDev: -1.5,
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bb, err := NewBollingerBands(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, bb)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, bb)
				assert.Equal(t, tt.params.Period, bb.params.Period)
				assert.Equal(t, tt.params.StdDev, bb.params.StdDev)
			}
		})
	}
}
