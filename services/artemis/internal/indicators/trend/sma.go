// Package trend provides simple moving average (SMA) calculations
package trend

import (
	"errors"
	"fmt"
)

// SMA represents a Simple Moving Average calculator with a fixed window size.
type SMA struct {
	window int // window is the number of periods over which the average is computed.
}

type MA interface {
	Calculate(prices []float64) ([]float64, error)
}

// NewSMA creates a new Simple Moving Average calculator with the given window size.
// Returns an error if the window size is not a positive integer.
func NewSMA(window int) (*SMA, error) {
	if window <= 0 {
		return nil, errors.New("window size must be positive")
	}
	return &SMA{window: window}, nil
}

// Calculate computes the simple moving average of the input prices slice.
// It returns a slice of length len(prices)-window+1, where each element is the average
// of a sliding window of size window. If there are not enough data points,
// an error is returned.
func (s *SMA) Calculate(prices []float64) ([]float64, error) {
	if len(prices) < s.window {
		return nil, fmt.Errorf("not enough data points: got %d, need %d", len(prices), s.window)
	}

	// Preallocate result slice: one average per full window.
	sma := make([]float64, len(prices)-s.window+1)

	// Compute the sum of the first window.
	sum := 0.0
	for i := range s.window {
		sum += prices[i]
	}
	sma[0] = sum / float64(s.window)

	// Slide the window across the rest of the prices.
	for i := s.window; i < len(prices); i++ {
		sum += prices[i] - prices[i-s.window]
		sma[i-s.window+1] = sum / float64(s.window)
	}

	return sma, nil
}
