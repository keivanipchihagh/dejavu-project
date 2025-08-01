package indicators

import (
	"reflect"
	"testing"
)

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
