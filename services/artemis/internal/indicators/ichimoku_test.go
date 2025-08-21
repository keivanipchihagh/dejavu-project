package indicators

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIchimoku_NewIchimoku(t *testing.T) {
	tests := []struct {
		name         string
		TenkanPeriod int
		KijunPeriod  int
		SenkouSpanB  int
		Displacement int
		expectError  bool
	}{
		{
			name:         "Valid periods 9, 26, 52, 26",
			TenkanPeriod: 9,
			KijunPeriod:  26,
			SenkouSpanB:  52,
			Displacement: 26,
			expectError:  false,
		},
		{
			name:         "Valid periods 5, 10, 15, 5",
			TenkanPeriod: 5,
			KijunPeriod:  10,
			SenkouSpanB:  15,
			Displacement: 5,
			expectError:  false,
		},
		{
			name:         "Invalid TenkanPeriod 0",
			TenkanPeriod: 0,
			KijunPeriod:  26,
			SenkouSpanB:  52,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Invalid KijunPeriod 0",
			TenkanPeriod: 9,
			KijunPeriod:  0,
			SenkouSpanB:  52,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Invalid SenkouSpanB 0",
			TenkanPeriod: 9,
			KijunPeriod:  26,
			SenkouSpanB:  0,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Invalid Displacement 0",
			TenkanPeriod: 9,
			KijunPeriod:  26,
			SenkouSpanB:  52,
			Displacement: 0,
			expectError:  true,
		},
		{
			name:         "Negative TenkanPeriod",
			TenkanPeriod: -9,
			KijunPeriod:  26,
			SenkouSpanB:  52,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Negative KijunPeriod",
			TenkanPeriod: 9,
			KijunPeriod:  -26,
			SenkouSpanB:  52,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Negative SenkouSpanB",
			TenkanPeriod: 9,
			KijunPeriod:  26,
			SenkouSpanB:  -52,
			Displacement: 26,
			expectError:  true,
		},
		{
			name:         "Negative Displacement",
			TenkanPeriod: 9,
			KijunPeriod:  26,
			SenkouSpanB:  52,
			Displacement: -26,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ichimoku, err := NewIchimoku(IchimokuParams{
				TenkanPeriod: tt.TenkanPeriod,
				KijunPeriod:  tt.KijunPeriod,
				SenkouSpanB:  tt.SenkouSpanB,
				Displacement: tt.Displacement,
			})

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, ichimoku)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, ichimoku)
				assert.Equal(t, tt.TenkanPeriod, ichimoku.params.TenkanPeriod)
				assert.Equal(t, tt.KijunPeriod, ichimoku.params.KijunPeriod)
				assert.Equal(t, tt.SenkouSpanB, ichimoku.params.SenkouSpanB)
				assert.Equal(t, tt.Displacement, ichimoku.params.Displacement)
			}
		})
	}
}
