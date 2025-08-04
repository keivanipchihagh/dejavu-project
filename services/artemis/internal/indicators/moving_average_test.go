package indicators

import (
	"reflect"
	"testing"
)

// ===========================================================================
// Exponential Moving Average (EMA)
// ===========================================================================

func TestEMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	ema := NewEMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := ema.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// alpha = 2/(3+1) = 0.5
	// initial EMA = (1+2+3)/3 = 2
	// next: 0.5*4 + 0.5*2 = 3
	// next: 0.5*5 + 0.5*3 = 4
	want := []float64{2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("EMA.Calculate = %v, want %v", got, want)
	}
}

// ===========================================================================
// Simple Moving Average (SMA)
// ===========================================================================

func TestSMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	sma := NewSMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := sma.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []float64{2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SMA.Calculate = %v, want %v", got, want)
	}
}

// ===========================================================================
// Simple Moving Average (SMA)
// ===========================================================================

func TestWMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	wma := NewWMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := wma.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Weights per window: [1,2,3], denom = 1+2+3 = 6
	// windows:
	//  [1,2,3] → (1*1 + 2*2 + 3*3)/6 = 14/6 ≈ 2.3333
	//  [2,3,4] → (1*2 + 2*3 + 3*4)/6 = 20/6 ≈ 3.3333
	//  [3,4,5] → (1*3 + 2*4 + 3*5)/6 = 26/6 ≈ 4.3333
	want := []float64{
		14.0 / 6.0,
		20.0 / 6.0,
		26.0 / 6.0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WMA.Calculate = %v, want %v", got, want)
	}
}
