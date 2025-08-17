package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestRSI_NewRSI(t *testing.T) {
	// Test valid parameters
	rsi, err := NewRSI(RSIParams{Period: 14})
	if err != nil {
		t.Errorf("NewRSI failed with valid params: %v", err)
	}
	if rsi == nil {
		t.Error("NewRSI returned nil with valid params")
	}

	// Test invalid parameters - zero period
	_, err = NewRSI(RSIParams{Period: 0})
	if err == nil {
		t.Error("NewRSI should fail with zero period")
	}

	// Test invalid parameters - negative period
	_, err = NewRSI(RSIParams{Period: -1})
	if err == nil {
		t.Error("NewRSI should fail with negative period")
	}
}

func TestRSI_Calculation(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 14})

	result, err := rsi.Calculate(testData)
	if err != nil {
		t.Errorf("RSI calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("RSI returned empty result")
	}

	// Verify result length: need at least period+1 values
	expectedLength := len(testData) - 14
	if len(result) != expectedLength {
		t.Errorf("RSI result length = %d, expected %d", len(result), expectedLength)
	}

	// RSI should be between 0 and 100
	for i, val := range result {
		if val.LessThan(decimal.Zero) || val.GreaterThan(decimal.NewFromInt(100)) {
			t.Errorf("RSI value at index %d = %s, should be between 0 and 100", i, val.String())
		}
	}

	t.Logf("RSI: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestRSI_EdgeCases(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 3})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
	}

	result, err := rsi.Calculate(minData)
	if err != nil {
		t.Errorf("RSI calculation with minimum data failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("Expected non-empty result with minimum data")
	}

	// Test with insufficient data
	insufficientData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
	}

	_, err = rsi.Calculate(insufficientData)
	if err == nil {
		t.Error("RSI should fail with insufficient data")
	}
}

func TestRSI_ConstantValues(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 3})

	// Test with constant values (no price changes)
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := rsi.Calculate(constantData)
	if err != nil {
		t.Errorf("RSI calculation with constant values failed: %v", err)
	}

	// With no price changes, RSI should be 100 (no losses, only gains of 0)
	expectedRSI := decimal.NewFromInt(100)
	if !result[0].Equal(expectedRSI) {
		t.Errorf("RSI with constant values = %s, expected %s", result[0].String(), expectedRSI.String())
	}
}

func TestRSI_AllGains(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 3})

	// Test with all gains (monotonic increasing)
	gainData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
	}

	result, err := rsi.Calculate(gainData)
	if err != nil {
		t.Errorf("RSI calculation with all gains failed: %v", err)
	}

	// With all gains, RSI should be 100
	expectedRSI := decimal.NewFromInt(100)
	if !result[0].Equal(expectedRSI) {
		t.Errorf("RSI with all gains = %s, expected %s", result[0].String(), expectedRSI.String())
	}
}

func TestRSI_AllLosses(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 3})

	// Test with all losses (monotonic decreasing)
	lossData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(99.0),
		decimal.NewFromFloat(98.0),
		decimal.NewFromFloat(97.0),
	}

	result, err := rsi.Calculate(lossData)
	if err != nil {
		t.Errorf("RSI calculation with all losses failed: %v", err)
	}

	// With all losses, RSI should be 0
	expectedRSI := decimal.NewFromInt(0)
	if !result[0].Equal(expectedRSI) {
		t.Errorf("RSI with all losses = %s, expected %s", result[0].String(), expectedRSI.String())
	}
}

func TestRSI_ManualCalculation(t *testing.T) {
	rsi, _ := NewRSI(RSIParams{Period: 2})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0), // +2 gain
		decimal.NewFromFloat(101.0), // -1 loss
		decimal.NewFromFloat(103.0), // +2 gain
	}

	result, err := rsi.Calculate(testData)
	if err != nil {
		t.Errorf("RSI calculation failed: %v", err)
	}

	// Verify that RSI values are calculated
	if len(result) == 0 {
		t.Error("RSI should return non-empty result")
	}

	// With period 2, we need 3 values to calculate the first RSI
	// First RSI: avgGain = 2, avgLoss = 0, RSI = 100
	// Second RSI: avgGain = 2, avgLoss = 1, RSI = 100 - (100/(1+2)) = 100 - 33.33 = 66.67
	// Note: This is approximate due to decimal precision and smoothing
	if result[0].LessThan(decimal.NewFromInt(60)) || result[0].GreaterThan(decimal.NewFromInt(70)) {
		t.Errorf("First RSI = %s, expected approximately 66.67", result[0].String())
	}
}

func TestRSI_DifferentPeriods(t *testing.T) {
	// Test with different period values
	testCases := []struct {
		name        string
		period      int
		shouldError bool
	}{
		{"Standard period", 14, false},
		{"Short period", 3, false},
		{"Long period", 50, false},
		{"Zero period", 0, true},
		{"Negative period", -1, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewRSI(RSIParams{Period: tc.period})

			if tc.shouldError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tc.shouldError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
