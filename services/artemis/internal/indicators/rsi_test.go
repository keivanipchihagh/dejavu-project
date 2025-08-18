package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

var testData = []decimal.Decimal{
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
	decimal.NewFromFloat(113.0),
	decimal.NewFromFloat(114.0),
	decimal.NewFromFloat(115.0),
	decimal.NewFromFloat(116.0),
	decimal.NewFromFloat(117.0),
	decimal.NewFromFloat(118.0),
	decimal.NewFromFloat(119.0),
}

func TestNewRSI(t *testing.T) {
	rsi, err := NewRSI(RSIParams{Period: 14})
	if err != nil {
		t.Errorf("NewRSI failed: %v", err)
	}

	if rsi == nil {
		t.Error("NewRSI returned nil with valid params")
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
	manualTestData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0), // +2 gain
		decimal.NewFromFloat(101.0), // -1 loss
		decimal.NewFromFloat(103.0), // +2 gain
	}

	result, err := rsi.Calculate(manualTestData)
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
		name   string
		period int
	}{
		{"Standard period", 14},
		{"Short period", 3},
		{"Long period", 50},
		{"Zero period", 0},
		{"Negative period", -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewRSI(RSIParams{Period: tc.period})
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
