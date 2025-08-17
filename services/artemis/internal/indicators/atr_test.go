package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestATR_NewATR(t *testing.T) {
	// Test valid parameters
	atr, err := NewATR(ATRParams{Period: 14})
	if err != nil {
		t.Errorf("NewATR failed with valid params: %v", err)
	}
	if atr == nil {
		t.Error("NewATR returned nil with valid params")
	}

	// Test invalid parameters
	_, err = NewATR(ATRParams{Period: 0})
	if err == nil {
		t.Error("NewATR should fail with period 0")
	}

	_, err = NewATR(ATRParams{Period: -1})
	if err == nil {
		t.Error("NewATR should fail with negative period")
	}
}

func TestATR_Calculation(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 14})

	result, err := atr.Calculate(testData)
	if err != nil {
		t.Errorf("ATR calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("ATR returned empty result")
	}

	// Verify result length: need period+1 values to start, so result length is n-period
	expectedLength := len(testData) - 14
	if len(result) != expectedLength {
		t.Errorf("ATR result length = %d, expected %d", len(result), expectedLength)
	}

	// Verify ATR values are non-negative
	for i, val := range result {
		if val.LessThan(decimal.Zero) {
			t.Errorf("ATR value at index %d is negative: %s", i, val.String())
		}
	}

	t.Logf("ATR: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestATR_EdgeCases(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 5})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
		decimal.NewFromFloat(105.0),
	}

	result, err := atr.Calculate(minData)
	if err != nil {
		t.Errorf("ATR calculation with minimum data failed: %v", err)
	}

	if len(result) != 1 {
		t.Errorf("Expected 1 result with minimum data, got %d", len(result))
	}

	// Test with insufficient data
	insufficientData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
	}

	_, err = atr.Calculate(insufficientData)
	if err == nil {
		t.Error("ATR should fail with insufficient data")
	}
}

func TestATR_ConstantValues(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 3})

	// Test with constant values (no price changes)
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := atr.Calculate(constantData)
	if err != nil {
		t.Errorf("ATR calculation with constant values failed: %v", err)
	}

	// With no price changes, ATR should be 0
	expectedATR := decimal.Zero
	if !result[0].Equal(expectedATR) {
		t.Errorf("ATR with constant values = %s, expected %s", result[0].String(), expectedATR.String())
	}
}

func TestATR_LinearTrend(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 3})

	// Test with linear increasing trend
	trendData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
	}

	result, err := atr.Calculate(trendData)
	if err != nil {
		t.Errorf("ATR calculation with trend data failed: %v", err)
	}

	// Verify ATR is calculated correctly
	if result[0].Equal(decimal.Zero) {
		t.Error("ATR should not be zero with trend data")
	}

	// Manual calculation: TR = [1, 1, 1], ATR = (1+1+1)/3 = 1
	expectedATR := decimal.NewFromFloat(1.0)
	if !result[0].Equal(expectedATR) {
		t.Errorf("ATR with linear trend = %s, expected %s", result[0].String(), expectedATR.String())
	}
}

func TestATR_VolatileData(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 3})

	// Test with volatile data
	volatileData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(110.0), // +10
		decimal.NewFromFloat(90.0),  // -20
		decimal.NewFromFloat(120.0), // +30
	}

	result, err := atr.Calculate(volatileData)
	if err != nil {
		t.Errorf("ATR calculation with volatile data failed: %v", err)
	}

	// Manual calculation: TR = [10, 20, 30], ATR = (10+20+30)/3 = 20
	expectedATR := decimal.NewFromFloat(20.0)
	if !result[0].Equal(expectedATR) {
		t.Errorf("ATR with volatile data = %s, expected %s", result[0].String(), expectedATR.String())
	}
}

func TestATR_ManualCalculation(t *testing.T) {
	atr, _ := NewATR(ATRParams{Period: 2})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(104.0),
	}

	result, err := atr.Calculate(testData)
	if err != nil {
		t.Errorf("ATR calculation failed: %v", err)
	}

	// Manual calculation:
	// TR = [2, 2]
	// ATR = (2 + 2) / 2 = 2

	expectedATR := decimal.NewFromFloat(2.0)
	if !result[0].Equal(expectedATR) {
		t.Errorf("ATR manual calculation verification failed: got %s, expected %s", result[0].String(), expectedATR.String())
	}
}
