package trend

import "testing"

func TestEMA_Calculate(t *testing.T) {
	ema, err := NewEMA(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	prices := []float64{1, 2, 3, 4, 5, 6, 7}
	result, err := ema.Calculate(prices)
	if err != nil {
		t.Fatalf("calculation failed: %v", err)
	}

	// Expect 0.0 in the first 2 values, and real EMA afterward
	if result[2] == 0.0 {
		t.Errorf("EMA should have been initialized at index 2")
	}
}
