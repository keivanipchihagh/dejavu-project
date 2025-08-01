package indicators

import (
	"reflect"
	"testing"
)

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
