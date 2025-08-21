package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMACD_NewMACD(t *testing.T) {
	tests := []struct {
		name         string
		fastPeriod   int
		slowPeriod   int
		signalPeriod int
		expectError  bool
	}{
		{
			name:         "Valid periods 12, 26, 9",
			fastPeriod:   12,
			slowPeriod:   26,
			signalPeriod: 9,
			expectError:  false,
		},
		{
			name:         "Valid periods 5, 10, 3",
			fastPeriod:   5,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  false,
		},
		{
			name:         "Invalid fast period 0",
			fastPeriod:   0,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Invalid slow period 0",
			fastPeriod:   5,
			slowPeriod:   0,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Invalid signal period 0",
			fastPeriod:   5,
			slowPeriod:   10,
			signalPeriod: 0,
			expectError:  true,
		},
		{
			name:         "Fast period greater than or equal to slow period",
			fastPeriod:   15,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Negative fast period",
			fastPeriod:   -1,
			slowPeriod:   10,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Negative slow period",
			fastPeriod:   5,
			slowPeriod:   -1,
			signalPeriod: 3,
			expectError:  true,
		},
		{
			name:         "Negative signal period",
			fastPeriod:   5,
			slowPeriod:   10,
			signalPeriod: -1,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			macd, err := NewMACD(MACDParams{FastPeriod: tt.fastPeriod, SlowPeriod: tt.slowPeriod, SignalPeriod: tt.signalPeriod})

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, macd)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, macd)
				assert.Equal(t, tt.fastPeriod, macd.params.FastPeriod)
				assert.Equal(t, tt.slowPeriod, macd.params.SlowPeriod)
				assert.Equal(t, tt.signalPeriod, macd.params.SignalPeriod)
			}
		})
	}
}
