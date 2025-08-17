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

	// Test invalid parameters - zero tenkan period
	_, err = NewIchimoku(IchimokuParams{
		TenkanPeriod: 0,
		KijunPeriod:  26,
		SenkouSpanB:  52,
		Displacement: 26,
	})
	if err == nil {
		t.Error("NewIchimoku should fail with zero tenkan period")
	}

	// Test invalid parameters - zero kijun period
	_, err = NewIchimoku(IchimokuParams{
		TenkanPeriod: 9,
		KijunPeriod:  0,
		SenkouSpanB:  52,
		Displacement: 26,
	})
	if err == nil {
		t.Error("NewIchimoku should fail with zero kijun period")
	}

	// Test invalid parameters - zero senkou span B period
	_, err = NewIchimoku(IchimokuParams{
		TenkanPeriod: 9,
		KijunPeriod:  26,
		SenkouSpanB:  0,
		Displacement: 26,
	})
	if err == nil {
		t.Error("NewIchimoku should fail with zero senkou span B period")
	}

	// Test invalid parameters - zero displacement
	_, err = NewIchimoku(IchimokuParams{
		TenkanPeriod: 9,
		KijunPeriod:  26,
		SenkouSpanB:  52,
		Displacement: 0,
	})
	if err == nil {
		t.Error("NewIchimoku should fail with zero displacement")
	}
}

func TestIchimoku_Calculation(t *testing.T) {
	ichimoku, _ := NewIchimoku(IchimokuParams{
		TenkanPeriod: 9,
		KijunPeriod:  26,
		SenkouSpanB:  52,
		Displacement: 26,
	})

	// Verify result length: need at least maxPeriod + displacement values
	// maxPeriod = max(9, 26, 52) = 52, displacement = 26
	// minRequired = 52 + 26 = 78, but we have 50 values, so it should fail
	if len(testData) < 78 {
		// Should fail with insufficient data
		_, err := ichimoku.Calculate(testData)
		if err == nil {
			t.Error("Ichimoku should fail with insufficient data")
		}
		return
	}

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

	// Test with insufficient data
	insufficientData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
	}

	_, err = ichimoku.Calculate(insufficientData)
	if err == nil {
		t.Error("Ichimoku should fail with insufficient data")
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
		shouldError  bool
	}{
		{"Standard periods", 9, 26, 52, 26, false},
		{"Short periods", 3, 5, 7, 5, false},
		{"Long periods", 20, 40, 80, 40, false},
		{"Zero tenkan", 0, 26, 52, 26, true},
		{"Zero kijun", 9, 0, 52, 26, true},
		{"Zero senkou", 9, 26, 0, 26, true},
		{"Zero displacement", 9, 26, 52, 0, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewIchimoku(IchimokuParams{
				TenkanPeriod: tc.tenkanPeriod,
				KijunPeriod:  tc.kijunPeriod,
				SenkouSpanB:  tc.senkouSpanB,
				Displacement: tc.displacement,
			})

			if tc.shouldError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tc.shouldError && err != nil {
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
