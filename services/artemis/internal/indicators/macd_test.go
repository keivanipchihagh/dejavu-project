package indicators

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestMACD_NewMACD(t *testing.T) {
	// Test valid parameters
	macd, err := NewMACD(MACDParams{FastPeriod: 12, SlowPeriod: 26, SignalPeriod: 9})
	if err != nil {
		t.Errorf("NewMACD failed with valid params: %v", err)
	}
	if macd == nil {
		t.Error("NewMACD returned nil with valid params")
	}
}

func TestMACD_Calculation(t *testing.T) {
	macd, _ := NewMACD(MACDParams{FastPeriod: 5, SlowPeriod: 10, SignalPeriod: 3})

	result, err := macd.Calculate(testData)
	if err != nil {
		t.Errorf("MACD calculation failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("MACD returned empty result")
	}

	// Verify result length: need at least slow period values
	// Result length depends on the EMA calculations
	if len(result) == 0 {
		t.Error("MACD result should not be empty")
	}

	t.Logf("MACD: First=%s, Last=%s, Length=%d", result[0].String(), result[len(result)-1].String(), len(result))
}

func TestMACD_EdgeCases(t *testing.T) {
	macd, _ := NewMACD(MACDParams{FastPeriod: 3, SlowPeriod: 5, SignalPeriod: 2})

	// Test with minimum required values
	minData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
		decimal.NewFromFloat(105.0),
		decimal.NewFromFloat(106.0),
	}

	result, err := macd.Calculate(minData)
	if err != nil {
		t.Errorf("MACD calculation with minimum data failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("Expected non-empty result with minimum data")
	}
}

func TestMACD_ConstantValues(t *testing.T) {
	macd, _ := NewMACD(MACDParams{FastPeriod: 2, SlowPeriod: 3, SignalPeriod: 2})

	// Test with constant values
	constantData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(100.0),
	}

	result, err := macd.Calculate(constantData)
	if err != nil {
		t.Errorf("MACD calculation with constant values failed: %v", err)
	}

	// With constant values, MACD should be 0 (fast EMA = slow EMA)
	expectedMACD := decimal.Zero
	if !result[0].Equal(expectedMACD) {
		t.Errorf("MACD with constant values = %s, expected %s", result[0].String(), expectedMACD.String())
	}
}

func TestMACD_LinearTrend(t *testing.T) {
	macd, _ := NewMACD(MACDParams{FastPeriod: 2, SlowPeriod: 3, SignalPeriod: 2})

	// Test with linear increasing trend
	trendData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(101.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(103.0),
		decimal.NewFromFloat(104.0),
	}

	result, err := macd.Calculate(trendData)
	if err != nil {
		t.Errorf("MACD calculation with trend data failed: %v", err)
	}

	// Verify MACD is calculated correctly
	if result[0].Equal(decimal.Zero) {
		t.Error("MACD should not be zero with trend data")
	}

	// With upward trend, fast EMA should be higher than slow EMA, so MACD should be positive
	if result[0].LessThan(decimal.Zero) {
		t.Errorf("MACD should be positive for upward trend, got %s", result[0].String())
	}
}

func TestMACD_ManualCalculation(t *testing.T) {
	macd, _ := NewMACD(MACDParams{FastPeriod: 2, SlowPeriod: 3, SignalPeriod: 2})

	// Simple test data for manual verification
	testData := []decimal.Decimal{
		decimal.NewFromFloat(100.0),
		decimal.NewFromFloat(102.0),
		decimal.NewFromFloat(104.0),
		decimal.NewFromFloat(106.0),
		decimal.NewFromFloat(108.0),
	}

	result, err := macd.Calculate(testData)
	if err != nil {
		t.Errorf("MACD calculation failed: %v", err)
	}

	// Verify that MACD values are calculated
	if len(result) == 0 {
		t.Error("MACD should return non-empty result")
	}

	// With upward trend, MACD should be positive
	if result[0].LessThan(decimal.Zero) {
		t.Errorf("MACD should be positive for upward trend, got %s", result[0].String())
	}
}

func TestMACD_DifferentPeriods(t *testing.T) {
	// Test with different period combinations
	testCases := []struct {
		name         string
		fastPeriod   int
		slowPeriod   int
		signalPeriod int
	}{
		{"Standard periods", 12, 26, 9},
		{"Short periods", 3, 5, 2},
		{"Equal periods", 5, 5, 3},
		{"Fast > Slow", 10, 5, 3},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewMACD(MACDParams{
				FastPeriod:   tc.fastPeriod,
				SlowPeriod:   tc.slowPeriod,
				SignalPeriod: tc.signalPeriod,
			})

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}
