package indicators

import "fmt"

type EMA struct {
	Indicator
}

func NewEMA(parameters map[string]any) *EMA {
	return &EMA{
		Indicator: Indicator{
			code:        "EMA",
			title:       "Exponential Moving Average",
			description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "exponential"},
			parameters:  parameters,
		},
	}
}

func (i *EMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.parameters["window"].(int)

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate EMA: have %d, need %d", n, window)
	}

	// Preallocate result slice: one EMA per position after the initial window.
	ema := make([]float64, n-window+1)

	// Initialize the first EMA value as a simple average of the first window
	sum := 0.0
	for j := 0; j < window; j++ {
		sum += values[j]
	}
	ema[0] = sum / float64(window)

	// Smoothing factor
	alpha := 2.0 / (float64(window) + 1.0)

	// Compute EMA for the rest of the values
	for iVal := window; iVal < n; iVal++ {
		idx := iVal - window + 1
		ema[idx] = alpha*values[iVal] + (1.0-alpha)*ema[idx-1]
	}

	return ema, nil
}
