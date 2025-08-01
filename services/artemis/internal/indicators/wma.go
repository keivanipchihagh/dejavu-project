package indicators

import "fmt"

type WMA struct {
	Indicator
}

func NewWMA(parameters map[string]any) *WMA {
	return &WMA{
		Indicator: Indicator{
			code:        "WMA",
			title:       "Weighted Moving Average",
			description: "The Weighted Moving Average (WMA) assigns linearly increasing weights to the last N values, giving more importance to recent data while smoothing noise.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "weighted"},
			parameters:  parameters,
		},
	}
}

func (i *WMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.parameters["window"].(int)

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate WMA: have %d, need %d", n, window)
	}

	// Preallocate result slice: one average per full window.
	wma := make([]float64, n-window+1)

	// Denominator is the sum of weights 1+2+...+window
	denom := float64(window * (window + 1) / 2)

	// Compute WMA for each window
	for idx := 0; idx <= n-window; idx++ {
		sum := 0.0
		for j := 0; j < window; j++ {
			weight := float64(j + 1)
			sum += weight * values[idx+j]
		}
		wma[idx] = sum / denom
	}

	return wma, nil
}
