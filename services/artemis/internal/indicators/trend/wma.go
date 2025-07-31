package trend

import (
	"errors"
	"fmt"
)

type WMA struct {
	Window int
}

func NewWMA(window int) (*WMA, error) {
	if window <= 0 {
		return nil, errors.New("window size must be positive")
	}
	return &WMA{Window: window}, nil
}

func (w *WMA) Calculate(prices []float64) ([]float64, error) {
	if len(prices) < w.Window {
		return nil, fmt.Errorf("not enough data points: got %d, need %d", len(prices), w.Window)
	}

	weights := 0
	for i := 1; i <= w.Window; i++ {
		weights += i
	}

	wma := make([]float64, len(prices)-w.Window+1)
	for i := 0; i <= len(prices)-w.Window; i++ {
		sum := 0.0
		for j := 0; j < w.Window; j++ {
			sum += prices[i+j] * float64(j+1)
		}
		wma[i] = sum / float64(weights)
	}
	return wma, nil
}
