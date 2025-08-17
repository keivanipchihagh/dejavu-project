package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestCCI_NewCCI(t *testing.T) {
	// Test valid parameters
	cci, err := NewCCI(CCIParams{Period: 20})
	if err != nil {
		t.Errorf("NewCCI failed with valid params: %v", err)
	}
	if cci == nil {
		t.Error("NewCCI returned nil with valid params")
	}

	// Test invalid parameters
	_, err = NewCCI(CCIParams{Period: 0})
	if err == nil {
		t.Error("NewCCI should fail with period 0")
	}

	_, err = NewCCI(CCIParams{Period: -1})
	if err == nil {
		t.Error("NewCCI should fail with negative period")
	}
}

func TestCCI_Calculation(t *testing.T) {
	cci, _ := NewCCI(CCIParams{Period: 20})

	result, err := cci.Calculate(testData)
	if err != nil {
		t.Errorf("CCI calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("CCI returned empty result")
	}

	// Verify result length: one CCI value per full window
	expectedLength := len(testData) - 20 + 1
	if len(result) != expectedLength {
		t.Errorf("CCI result length = %d, expected %d", len(result), expectedLength)
	}

	t.Logf("CCI: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestCCI_EdgeCases(t *testing.T) {
	cci, _ := NewCCI(CCIParams{Period: 5})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
	}

	result, err := cci.Calculate(minData)
	if err != nil {
		t.Errorf("CCI calculation with minimum data failed: %v", err)
	}

	if len(result) != 1 {
		t.Errorf("Expected 1 result with minimum data, got %d", len(result))
	}

	// Test with insufficient data
	insufficientData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
	}

	_, err = cci.Calculate(insufficientData)
	if err == nil {
		t.Error("CCI should fail with insufficient data")
	}
}

func TestCCI_ConstantValues(t *testing.T) {
	cci, _ := NewCCI(CCIParams{Period: 3})

	// Test with constant values
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := cci.Calculate(constantData)
	if err != nil {
		t.Errorf("CCI calculation with constant values failed: %v", err)
	}

	// With constant values, mean deviation is 0, so CCI should be 0
	expectedCCI := decimal.Zero
	if !result[0].Equal(expectedCCI) {
		t.Errorf("CCI with constant values = %s, expected %s", result[0].String(), expectedCCI.String())
	}
}

func TestCCI_LinearTrend(t *testing.T) {
	cci, _ := NewCCI(CCIParams{Period: 3})

	// Test with linear increasing trend
	trendData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
	}

	result, err := cci.Calculate(trendData)
	if err != nil {
		t.Errorf("CCI calculation with trend data failed: %v", err)
	}

	// Verify CCI is calculated correctly
	if result[0].Equal(decimal.Zero) {
		t.Error("CCI should not be zero with trend data")
	}

	// CCI should be positive for upward trend
	if result[0].LessThan(decimal.Zero) {
		t.Errorf("CCI should be positive for upward trend, got %s", result[0].String())
	}
}

func TestCCI_ManualCalculation(t *testing.T) {
	cci, _ := NewCCI(CCIParams{Period: 3})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(104.0),
	}

	result, err := cci.Calculate(testData)
	if err != nil {
		t.Errorf("CCI calculation failed: %v", err)
	}

	// Manual calculation:
	// SMA = (100 + 102 + 104) / 3 = 102
	// Mean Deviation = (|100-102| + |102-102| + |104-102|) / 3 = (2 + 0 + 2) / 3 = 1.333...
	// CCI = (104 - 102) / (0.015 * 1.333...) = 2 / 0.02 = 100

	// The result should be around 100 (allowing for decimal precision)
	if result[0].LessThan(decimal.NewFromFloat(90)) || result[0].GreaterThan(decimal.NewFromFloat(110)) {
		t.Errorf("CCI manual calculation verification failed: got %s, expected around 100", result[0].String())
	}
}
