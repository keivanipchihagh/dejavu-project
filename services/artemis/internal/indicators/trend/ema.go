package trend

import (
	"errors"
	"fmt"
)

// EMA represents an Exponential Moving Average calculator with a fixed window size.
type EMA struct {
	window    int     // window is the number of periods over which the smoothing factor is applied.
	smoothing float64 // smoothing is the smoothing factor used to calculate the EMA.
}

// NewEMA creates a new Exponential Moving Average calculator with the given window size.
// Returns an error if the window size is not a positive integer.
func NewEMA(window int) (*EMA, error) {
	if window <= 0 {
		return nil, errors.New("window size must be positive")
	}
	return &EMA{
		window:    window,
		smoothing: 2.0 / float64(window+1),
	}, nil
}

// Calculate computes the exponential moving average of the input prices slice.
// It returns a slice of the same length as prices. The first window-1 entries
// are set to zero (you may choose to treat them as NaN), and the value at index
// window-1 is initialized as the simple moving average of the first window prices.
// Subsequent EMA values are calculated with smoothing factor α = 2/(window+1):
func (e *EMA) Calculate(prices []float64) ([]float64, error) {
	if len(prices) < e.window {
		return nil, fmt.Errorf("not enough data points: got %d, need %d", len(prices), e.window)
	}

	// Preallocate result slice; fill early values with zero.
	ema := make([]float64, len(prices))
	for i := 0; i < e.window-1; i++ {
		ema[i] = 0.0
	}

	// Compute initial EMA at index window-1 as simple moving average of first window prices.
	sum := 0.0
	for i := range e.window {
		sum += prices[i]
	}
	ema[e.window-1] = sum / float64(e.window)

	// Compute EMA for each subsequent price.
	for i := e.window; i < len(prices); i++ {
		ema[i] = (prices[i]-ema[i-1])*e.smoothing + ema[i-1]
	}

	return ema, nil
}
