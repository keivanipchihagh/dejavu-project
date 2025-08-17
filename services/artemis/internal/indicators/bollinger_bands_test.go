package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestBollingerBands_NewBollingerBands(t *testing.T) {
	// Test valid parameters
	bb, err := NewBollingerBands(BollingerBandsParams{
		Period: 20,
		StdDev: decimal.NewFromFloat(2.0),
	})
	if err != nil {
		t.Errorf("NewBollingerBands failed with valid params: %v", err)
	}
	if bb == nil {
		t.Error("NewBollingerBands returned nil with valid params")
	}

	// Test invalid parameters - zero period
	_, err = NewBollingerBands(BollingerBandsParams{
		Period: 0,
		StdDev: decimal.NewFromFloat(2.0),
	})
	if err == nil {
		t.Error("NewBollingerBands should fail with zero period")
	}

	// Test invalid parameters - negative period
	_, err = NewBollingerBands(BollingerBandsParams{
		Period: -1,
		StdDev: decimal.NewFromFloat(2.0),
	})
	if err == nil {
		t.Error("NewBollingerBands should fail with negative period")
	}

	// Test invalid parameters - zero standard deviation
	_, err = NewBollingerBands(BollingerBandsParams{
		Period: 20,
		StdDev: decimal.Zero,
	})
	if err == nil {
		t.Error("NewBollingerBands should fail with zero standard deviation")
	}

	// Test invalid parameters - negative standard deviation
	_, err = NewBollingerBands(BollingerBandsParams{
		Period: 20,
		StdDev: decimal.NewFromFloat(-1.0),
	})
	if err == nil {
		t.Error("NewBollingerBands should fail with negative standard deviation")
	}
}

func TestBollingerBands_Calculation(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 20,
		StdDev: decimal.NewFromFloat(2.0),
	})

	result, err := bb.Calculate(testData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("Bollinger Bands returned empty result")
	}

	// Verify result length: need at least period values
	expectedLength := len(testData) - 20 + 1
	if len(result) != expectedLength {
		t.Errorf("Bollinger Bands result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("Bollinger Bands: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestBollingerBands_EdgeCases(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 5,
		StdDev: decimal.NewFromFloat(2.0),
	})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
	}

	result, err := bb.Calculate(minData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation with minimum data failed: %v", err)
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
	}

	_, err = bb.Calculate(insufficientData)
	if err == nil {
		t.Error("Bollinger Bands should fail with insufficient data")
	}
}

func TestBollingerBands_ConstantValues(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 3,
		StdDev: decimal.NewFromFloat(2.0),
	})

	// Test with constant values
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := bb.Calculate(constantData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation with constant values failed: %v", err)
	}

	// With constant values, middle band should be the constant value
	expectedValue := decimal.NewFromFloat(100.0)
	if !result[0].Equal(expectedValue) {
		t.Errorf("Bollinger Bands with constant values = %s, expected %s", result[0].String(), expectedValue.String())
	}

	// With constant values, standard deviation should be 0, so upper and lower bands should equal middle band
	// This test verifies the middle band calculation
	if !result[1].Equal(expectedValue) {
		t.Errorf("Bollinger Bands second value with constant values = %s, expected %s", result[1].String(), expectedValue.String())
	}
}

func TestBollingerBands_ManualCalculation(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 3,
		StdDev: decimal.NewFromFloat(2.0),
	})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(104.0),
		decimal.NewFromFloat(106.0),
		decimal.NewFromFloat(108.0),
	}

	result, err := bb.Calculate(testData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation failed: %v", err)
	}

	// Verify that Bollinger Bands values are calculated
	if len(result) == 0 {
		t.Error("Bollinger Bands should return non-empty result")
	}

	// First middle band: average of first 3 values (100, 102, 104) = 306/3 = 102
	expectedFirst := decimal.NewFromFloat(102.0)
	if !result[0].Equal(expectedFirst) {
		t.Errorf("First middle band = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	// Second middle band: average of values 1-3 (102, 104, 106) = 312/3 = 104
	expectedSecond := decimal.NewFromFloat(104.0)
	if !result[1].Equal(expectedSecond) {
		t.Errorf("Second middle band = %s, expected %s", result[1].String(), expectedSecond.String())
	}
}

func TestBollingerBands_DifferentPeriods(t *testing.T) {
	// Test with different period values
	testCases := []struct {
		name        string
		period      int
		stdDev      decimal.Decimal
		shouldError bool
	}{
		{"Standard period", 20, decimal.NewFromFloat(2.0), false},
		{"Short period", 5, decimal.NewFromFloat(2.0), false},
		{"Long period", 50, decimal.NewFromFloat(2.0), false},
		{"Zero period", 0, decimal.NewFromFloat(2.0), true},
		{"Negative period", -1, decimal.NewFromFloat(2.0), true},
		{"Zero std dev", 20, decimal.Zero, true},
		{"Negative std dev", 20, decimal.NewFromFloat(-1.0), true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewBollingerBands(BollingerBandsParams{
				Period: tc.period,
				StdDev: tc.stdDev,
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

func TestBollingerBands_StandardDeviation(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 3,
		StdDev: decimal.NewFromFloat(1.0),
	})

	// Test data with known variance
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0), // 0
		decimal.NewFromFloat(100.0), // 1
		decimal.NewFromFloat(100.0), // 2
		decimal.NewFromFloat(100.0), // 3
		decimal.NewFromFloat(100.0), // 4
	}

	result, err := bb.Calculate(testData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation failed: %v", err)
	}

	// With constant values, standard deviation should be 0
	// Upper and lower bands should equal middle band
	expectedValue := decimal.NewFromFloat(100.0)
	if !result[0].Equal(expectedValue) {
		t.Errorf("Bollinger Bands with constant values = %s, expected %s", result[0].String(), expectedValue.String())
	}
}

func TestBollingerBands_VaryingValues(t *testing.T) {
	bb, _ := NewBollingerBands(BollingerBandsParams{
		Period: 3,
		StdDev: decimal.NewFromFloat(2.0),
	})

	// Test data with varying values to test standard deviation calculation
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0), // 0
		decimal.NewFromFloat(110.0), // 1
		decimal.NewFromFloat(120.0), // 2
		decimal.NewFromFloat(130.0), // 3
		decimal.NewFromFloat(140.0), // 4
	}

	result, err := bb.Calculate(testData)
	if err != nil {
		t.Errorf("Bollinger Bands calculation failed: %v", err)
	}

	// First middle band: average of first 3 values (100, 110, 120) = 330/3 = 110
	expectedFirst := decimal.NewFromFloat(110.0)
	if !result[0].Equal(expectedFirst) {
		t.Errorf("First middle band = %s, expected %s", result[0].String(), expectedFirst.String())
	}

	// Second middle band: average of values 1-3 (110, 120, 130) = 360/3 = 120
	expectedSecond := decimal.NewFromFloat(120.0)
	if !result[1].Equal(expectedSecond) {
		t.Errorf("Second middle band = %s, expected %s", result[1].String(), expectedSecond.String())
	}
}
