package indicators

import "fmt"

// ===========================================================================
// Exponential Moving Average (EMA)
// ===========================================================================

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

// ===========================================================================
// Simple Moving Average (SMA)
// ===========================================================================

type SMA struct {
	Indicator
}

func NewSMA(parameters map[string]any) *SMA {
	return &SMA{
		Indicator: Indicator{
			code:        "SMA",
			title:       "Simple Moving Average",
			description: "The Simple Moving Average (SMA) computes the unweighted mean of the last N values, smoothing out noise to highlight the underlying trend.",
			category:    "trend",
			tags:        []string{"trend", "moving average"},
			parameters:  parameters,
		},
	}
}

func (i *SMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.parameters["window"].(int)

	// Preallocate result slice: one average per full window.
	sma := make([]float64, len(values)-window+1)

	// Compute the sum of the first window.
	sum := 0.0
	for i := range window {
		sum += values[i]
	}
	sma[0] = sum / float64(window)

	// Slide the window across the rest of the values.
	for i := window; i < len(values); i++ {
		sum += values[i] - values[i-window]
		sma[i-window+1] = sum / float64(window)
	}

	return sma, nil
}

// ===========================================================================
// Simple Moving Average (SMA)
// ===========================================================================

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
