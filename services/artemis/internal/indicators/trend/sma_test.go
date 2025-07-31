package trend

import "testing"

func TestSMA_Calculate(t *testing.T) {
	sma, err := NewSMA(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	prices := []float64{1, 2, 3, 4, 5, 6}
	expected := []float64{2, 3, 4, 5}

	result, err := sma.Calculate(prices)
	if err != nil {
		t.Fatalf("calculation failed: %v", err)
	}

	if len(result) != len(expected) {
		t.Fatalf("expected length %d, got %d", len(expected), len(result))
	}

	for i := range expected {
		if result[i] != expected[i] {
			t.Errorf("at index %d, expected %v, got %v", i, expected[i], result[i])
		}
	}
}
