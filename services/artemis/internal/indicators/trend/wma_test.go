package trend

import "testing"

func TestWMA_Calculate(t *testing.T) {
	wma, err := NewWMA(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	prices := []float64{1, 2, 3, 4, 5, 6}
	expected := []float64{2.333333, 3.333333, 4.333333, 5.333333}

	result, err := wma.Calculate(prices)
	if err != nil {
		t.Fatalf("calculation failed: %v", err)
	}

	if len(result) != len(expected) {
		t.Fatalf("expected length %d, got %d", len(expected), len(result))
	}

	for i := range expected {
		if diff := result[i] - expected[i]; diff > 1e-5 || diff < -1e-5 {
			t.Errorf("at index %d, expected %.6f, got %.6f", i, expected[i], result[i])
		}
	}
}
