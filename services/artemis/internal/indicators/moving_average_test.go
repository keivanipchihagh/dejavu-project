package indicators

import (
	"math"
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

// ===========================================================================
// Hull Moving Average (HMA)
// ===========================================================================

func TestHMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 4}
	hma := NewHMA(params)
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8}

	got, err := hma.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// HMA calculation involves multiple WMA steps
	// For window=4: halfWindow=2, sqrtWindow=2
	// This is a complex calculation, so we'll test the basic structure
	if len(got) == 0 {
		t.Error("HMA.Calculate returned empty result")
	}

	// Check that HMA values are reasonable (not NaN or infinite)
	for i, val := range got {
		if math.IsNaN(val) || math.IsInf(val, 0) {
			t.Errorf("HMA.Calculate[%d] = %v, expected finite value", i, val)
		}
	}
}

// ===========================================================================
// Double Exponential Moving Average (DEMA)
// ===========================================================================

func TestDEMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	dema := NewDEMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := dema.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// DEMA calculation: 2*EMA1 - EMA2
	// alpha = 2/(3+1) = 0.5
	// EMA1: [2, 3, 4] (same as regular EMA)
	// EMA2: [2, 2.5, 3.25] (EMA of EMA1)
	// DEMA: [2*2-2, 2*3-2.5, 2*4-3.25] = [2, 3.5, 4.75]
	want := []float64{2, 3.5, 4.75}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DEMA.Calculate = %v, want %v", got, want)
	}
}

// ===========================================================================
// Triple Exponential Moving Average (TEMA)
// ===========================================================================

func TestTEMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	tema := NewTEMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := tema.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// TEMA calculation: 3*EMA1 - 3*EMA2 + EMA3
	// alpha = 2/(3+1) = 0.5
	// EMA1: [2, 3, 4]
	// EMA2: [2, 2.5, 3.25]
	// EMA3: [2, 2.25, 2.875]
	// TEMA: [3*2-3*2+2, 3*3-3*2.5+2.25, 3*4-3*3.25+2.875]
	//      = [2, 5.25, 7.625]
	want := []float64{2, 5.25, 7.625}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TEMA.Calculate = %v, want %v", got, want)
	}
}

// ===========================================================================
// Kaufman Adaptive Moving Average (KAMA)
// ===========================================================================

func TestKAMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	kama := NewKAMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := kama.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// KAMA is adaptive and complex, so we'll test basic structure
	if len(got) == 0 {
		t.Error("KAMA.Calculate returned empty result")
	}

	// Check that KAMA values are reasonable (not NaN or infinite)
	for i, val := range got {
		if math.IsNaN(val) || math.IsInf(val, 0) {
			t.Errorf("KAMA.Calculate[%d] = %v, expected finite value", i, val)
		}
	}
}

func TestKAMA_Calculate_ConstantValues(t *testing.T) {
	params := map[string]any{"window": 3}
	kama := NewKAMA(params)
	values := []float64{5, 5, 5, 5, 5} // Constant values

	got, err := kama.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// For constant values, KAMA should remain constant
	for i, val := range got {
		if math.Abs(val-5.0) > 0.001 {
			t.Errorf("KAMA.Calculate[%d] = %v, expected ~5.0 for constant input", i, val)
		}
	}
}

// ===========================================================================
// Triangular Moving Average (TMA)
// ===========================================================================

func TestTMA_Calculate_SlidingWindow(t *testing.T) {
	params := map[string]any{"window": 4}
	tma := NewTMA(params)
	values := []float64{1, 2, 3, 4, 5, 6}

	got, err := tma.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// TMA with window=4 uses triangular weights [1, 2, 3, 4]
	// Total weight = 1+2+3+4 = 10
	// windows:
	//  [1,2,3,4] → (1*1 + 2*2 + 3*3 + 4*4)/10 = 30/10 = 3
	//  [2,3,4,5] → (1*2 + 2*3 + 3*4 + 4*5)/10 = 40/10 = 4
	//  [3,4,5,6] → (1*3 + 2*4 + 3*5 + 4*6)/10 = 50/10 = 5
	want := []float64{3, 4, 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TMA.Calculate = %v, want %v", got, want)
	}
}

func TestTMA_Calculate_OddWindow(t *testing.T) {
	params := map[string]any{"window": 3}
	tma := NewTMA(params)
	values := []float64{1, 2, 3, 4, 5}

	got, err := tma.Calculate(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// TMA with window=3 uses triangular weights [1, 2, 1]
	// Total weight = 1+2+1 = 4
	// windows:
	//  [1,2,3] → (1*1 + 2*2 + 1*3)/4 = 8/4 = 2
	//  [2,3,4] → (1*2 + 2*3 + 1*4)/4 = 12/4 = 3
	//  [3,4,5] → (1*3 + 2*4 + 1*5)/4 = 16/4 = 4
	want := []float64{2, 3, 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TMA.Calculate = %v, want %v", got, want)
	}
}
