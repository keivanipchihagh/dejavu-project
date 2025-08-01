package indicators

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
