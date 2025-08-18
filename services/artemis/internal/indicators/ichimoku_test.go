package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestIchimoku_NewIchimoku(t *testing.T) {
	// Test valid parameters
	ichimoku, err := NewIchimoku(IchimokuParams{
		TenkanPeriod: 9,
		KijunPeriod:  26,
		SenkouSpanB:  52,
		Displacement: 26,
	})
	if err != nil {
		t.Errorf("NewIchimoku failed with valid params: %v", err)
	}
	if ichimoku == nil {
		t.Error("NewIchimoku returned nil with valid params")
	}
}

func TestIchimoku_Calculation(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 5,
		KijunPeriod:  10,
		SenkouSpanB:  15,
		Displacement: 5,
	})

	result, err := ichimoku.Calculate(testData)
	if err != nil {
		t.Errorf("Ichimoku calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("Ichimoku returned empty result")
	}

	t.Logf("Ichimoku: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestIchimoku_EdgeCases(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 3,
		KijunPeriod:  5,
		SenkouSpanB:  7,
		Displacement: 5,
	})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
		decimal.NewFromFloat(105.0),
		decimal.NewFromFloat(106.0),
		decimal.NewFromFloat(107.0),
		decimal.NewFromFloat(108.0),
		decimal.NewFromFloat(109.0),
		decimal.NewFromFloat(110.0),
		decimal.NewFromFloat(111.0),
		decimal.NewFromFloat(112.0),
	}

	result, err := ichimoku.Calculate(minData)
	if err != nil {
		t.Errorf("Ichimoku calculation with minimum data failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("Expected non-empty result with minimum data")
	}
}

func TestIchimoku_ConstantValues(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 3,
		KijunPeriod:  5,
		SenkouSpanB:  7,
		Displacement: 5,
	})

	// Test with constant values
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := ichimoku.Calculate(constantData)
	if err != nil {
		t.Errorf("Ichimoku calculation with constant values failed: %v", err)
	}

	// With constant values, midpoint should be the constant value
	expectedValue := decimal.NewFromFloat(100.0)
	if !result[0].Equal(expectedValue) {
		t.Errorf("Ichimoku with constant values = %s, expected %s", result[0].String(), expectedValue.String())
	}
}

func TestIchimoku_ManualCalculation(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 3,
		KijunPeriod:  5,
		SenkouSpanB:  7,
		Displacement: 5,
	})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0), // 0
		decimal.NewFromFloat(102.0), // 1
		decimal.NewFromFloat(101.0), // 2
		decimal.NewFromFloat(103.0), // 3
		decimal.NewFromFloat(104.0), // 4
		decimal.NewFromFloat(105.0), // 5
		decimal.NewFromFloat(106.0), // 6
		decimal.NewFromFloat(107.0), // 7
		decimal.NewFromFloat(108.0), // 8
		decimal.NewFromFloat(109.0), // 9
		decimal.NewFromFloat(110.0), // 10
		decimal.NewFromFloat(111.0), // 11
		decimal.NewFromFloat(112.0), // 12
	}

	result, err := ichimoku.Calculate(testData)
	if err != nil {
		t.Errorf("Ichimoku calculation failed: %v", err)
	}

	// Verify that Ichimoku values are calculated
	if len(result) == 0 {
		t.Error("Ichimoku should return non-empty result")
	}

	// First Tenkan-sen: period 3, high=102, low=100, midpoint=101
	expectedFirst := decimal.NewFromFloat(101.0)
	if !result[0].Equal(expectedFirst) {
		t.Errorf("First Tenkan-sen = %s, expected %s", result[0].String(), expectedFirst.String())
	}
}

func TestIchimoku_DifferentPeriods(t *testing.T) {
	// Test with different period combinations
	testCases := []struct {
		name         string
		tenkanPeriod int
		kijunPeriod  int
		senkouSpanB  int
		displacement int
	}{
		{"Standard periods", 9, 26, 52, 26},
		{"Short periods", 3, 5, 7, 5},
		{"Long periods", 20, 40, 80, 40},
		{"Zero tenkan", 0, 26, 52, 26},
		{"Zero kijun", 9, 0, 52, 26},
		{"Zero senkou", 9, 26, 0, 26},
		{"Zero displacement", 9, 26, 52, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewIchimoku(IchimokuParams{
				TenkanPeriod: tc.tenkanPeriod,
				KijunPeriod:  tc.kijunPeriod,
				SenkouSpanB:  tc.senkouSpanB,
				Displacement: tc.displacement,
			})

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestIchimoku_MidpointCalculation(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 3,
		KijunPeriod:  5,
		SenkouSpanB:  7,
		Displacement: 5,
	})

	// Test data with known highs and lows
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0), // 0
		decimal.NewFromFloat(105.0), // 1 - high
		decimal.NewFromFloat(98.0),  // 2 - low
		decimal.NewFromFloat(103.0), // 3
		decimal.NewFromFloat(104.0), // 4
		decimal.NewFromFloat(106.0), // 5
		decimal.NewFromFloat(107.0), // 6
		decimal.NewFromFloat(108.0), // 7
		decimal.NewFromFloat(109.0), // 8
		decimal.NewFromFloat(110.0), // 9
		decimal.NewFromFloat(111.0), // 10
		decimal.NewFromFloat(112.0), // 11
		decimal.NewFromFloat(113.0), // 12
	}

	result, err := ichimoku.Calculate(testData)
	if err != nil {
		t.Errorf("Ichimoku calculation failed: %v", err)
	}

	// First Tenkan-sen: period 3, high=105, low=98, midpoint=(105+98)/2=101.5
	expectedFirst := decimal.NewFromFloat(101.5)
	if !result[0].Equal(expectedFirst) {
		t.Errorf("First Tenkan-sen = %s, expected %s", result[0].String(), expectedFirst.String())
	}
}
