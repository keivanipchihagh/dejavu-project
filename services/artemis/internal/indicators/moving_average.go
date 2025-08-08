package indicators

import (
	"fmt"
	"math"
)

// ===========================================================================
// Exponential Moving Average (EMA)
// ===========================================================================

type EMA struct {
	BaseIndicator
	window int
}

func NewEMA(parameters map[string]any) (*EMA, error) {
	ema := &EMA{
		BaseIndicator: BaseIndicator{
			code:        "EMA",
			title:       "Exponential Moving Average",
			description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "exponential"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "period",
					Type:        ParamInt,
					Title:       "Period",
					Description: "Number of bars for EMA calculation",
					Default:     9,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := ema.ValidateAndFillParameters(ema.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	ema.window = parameters["period"].(int)
	return ema, nil
}

func (i *EMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate EMA: have %d, need %d", n, window)
	}

	// Preallocate result slice: one EMA per position after the initial window.
	ema := make([]float64, n-window+1)

	// Initialize the first EMA value as a simple average of the first window.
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
	BaseIndicator
	window int
}

func NewSMA(parameters map[string]any) (*SMA, error) {
	sma := &SMA{
		BaseIndicator: BaseIndicator{
			code:        "SMA",
			title:       "Simple Moving Average",
			description: "The Simple Moving Average (SMA) computes the unweighted mean of the last N values, smoothing out noise to highlight the underlying trend.",
			category:    "trend",
			tags:        []string{"trend", "moving average"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for SMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := sma.ValidateAndFillParameters(sma.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	sma.window = parameters["window"].(int)

	return sma, nil
}

func (i *SMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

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
	BaseIndicator
	window int
}

func NewWMA(parameters map[string]any) (*WMA, error) {
	wma := &WMA{
		BaseIndicator: BaseIndicator{
			code:        "WMA",
			title:       "Weighted Moving Average",
			description: "The Weighted Moving Average (WMA) assigns linearly increasing weights to the last N values, giving more importance to recent data while smoothing noise.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "weighted"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for WMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := wma.ValidateAndFillParameters(wma.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	wma.window = parameters["window"].(int)

	return wma, nil
}

func (i *WMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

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

// ===========================================================================
// Hull Moving Average (HMA)
// ===========================================================================

type HMA struct {
	BaseIndicator
	window int
}

func NewHMA(parameters map[string]any) (*HMA, error) {
	hma := &HMA{
		BaseIndicator: BaseIndicator{
			code:        "HMA",
			title:       "Hull Moving Average",
			description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "hull"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for HMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := hma.ValidateAndFillParameters(hma.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	hma.window = parameters["window"].(int)

	return hma, nil
}

func (i *HMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate HMA: have %d, need %d", n, window)
	}

	// Calculate WMA for half the window
	halfWindow := window / 2
	if halfWindow < 1 {
		halfWindow = 1
	}

	// Calculate WMA for full window
	fullWindow := window

	// Calculate WMA for sqrt of window
	sqrtWindow := int(float64(window) * 0.5)
	if sqrtWindow < 1 {
		sqrtWindow = 1
	}

	// Get WMA values for half window
	halfWMA := make([]float64, n-halfWindow+1)
	for i := 0; i <= n-halfWindow; i++ {
		sum := 0.0
		weightSum := 0.0
		for j := 0; j < halfWindow; j++ {
			weight := float64(j + 1)
			sum += weight * values[i+j]
			weightSum += weight
		}
		halfWMA[i] = sum / weightSum
	}

	// Get WMA values for full window
	fullWMA := make([]float64, n-fullWindow+1)
	for i := 0; i <= n-fullWindow; i++ {
		sum := 0.0
		weightSum := 0.0
		for j := 0; j < fullWindow; j++ {
			weight := float64(j + 1)
			sum += weight * values[i+j]
			weightSum += weight
		}
		fullWMA[i] = sum / weightSum
	}

	// Calculate raw HMA: 2 * halfWMA - fullWMA
	rawHMA := make([]float64, len(fullWMA))
	for i := range fullWMA {
		rawHMA[i] = 2*halfWMA[i] - fullWMA[i]
	}

	// Apply WMA to raw HMA with sqrt window
	hma := make([]float64, len(rawHMA)-sqrtWindow+1)
	for i := 0; i <= len(rawHMA)-sqrtWindow; i++ {
		sum := 0.0
		weightSum := 0.0
		for j := 0; j < sqrtWindow; j++ {
			weight := float64(j + 1)
			sum += weight * rawHMA[i+j]
			weightSum += weight
		}
		hma[i] = sum / weightSum
	}

	return hma, nil
}

// ===========================================================================
// Double Exponential Moving Average (DEMA)
// ===========================================================================

type DEMA struct {
	BaseIndicator
	window int
}

func NewDEMA(parameters map[string]any) (*DEMA, error) {
	dema := &DEMA{
		BaseIndicator: BaseIndicator{
			code:        "DEMA",
			title:       "Double Exponential Moving Average",
			description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice and subtracting the lag, providing faster response to price changes.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "double exponential"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for DEMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := dema.ValidateAndFillParameters(dema.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	dema.window = parameters["window"].(int)

	return dema, nil
}

func (i *DEMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate DEMA: have %d, need %d", n, window)
	}

	// Calculate first EMA
	alpha := 2.0 / (float64(window) + 1.0)
	ema1 := make([]float64, n-window+1)

	// Initialize first EMA
	sum := 0.0
	for j := 0; j < window; j++ {
		sum += values[j]
	}
	ema1[0] = sum / float64(window)

	// Calculate first EMA
	for i := window; i < n; i++ {
		idx := i - window + 1
		ema1[idx] = alpha*values[i] + (1.0-alpha)*ema1[idx-1]
	}

	// Calculate second EMA (EMA of EMA)
	ema2 := make([]float64, len(ema1))
	ema2[0] = ema1[0] // Initialize with first EMA value

	for i := 1; i < len(ema1); i++ {
		ema2[i] = alpha*ema1[i] + (1.0-alpha)*ema2[i-1]
	}

	// Calculate DEMA: 2*EMA1 - EMA2
	dema := make([]float64, len(ema1))
	for i := range ema1 {
		dema[i] = 2*ema1[i] - ema2[i]
	}

	return dema, nil
}

// ===========================================================================
// Triple Exponential Moving Average (TEMA)
// ===========================================================================

type TEMA struct {
	BaseIndicator
	window int
}

func NewTEMA(parameters map[string]any) (*TEMA, error) {
	tema := &TEMA{
		BaseIndicator: BaseIndicator{
			code:        "TEMA",
			title:       "Triple Exponential Moving Average",
			description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag, providing even faster response to price changes than DEMA.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "triple exponential"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for TEMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := tema.ValidateAndFillParameters(tema.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	tema.window = parameters["window"].(int)

	return tema, nil
}

func (i *TEMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate TEMA: have %d, need %d", n, window)
	}

	// Calculate first EMA
	alpha := 2.0 / (float64(window) + 1.0)
	ema1 := make([]float64, n-window+1)

	// Initialize first EMA
	sum := 0.0
	for j := 0; j < window; j++ {
		sum += values[j]
	}
	ema1[0] = sum / float64(window)

	// Calculate first EMA
	for i := window; i < n; i++ {
		idx := i - window + 1
		ema1[idx] = alpha*values[i] + (1.0-alpha)*ema1[idx-1]
	}

	// Calculate second EMA (EMA of EMA)
	ema2 := make([]float64, len(ema1))
	ema2[0] = ema1[0]

	for i := 1; i < len(ema1); i++ {
		ema2[i] = alpha*ema1[i] + (1.0-alpha)*ema2[i-1]
	}

	// Calculate third EMA (EMA of EMA of EMA)
	ema3 := make([]float64, len(ema1))
	ema3[0] = ema2[0]

	for i := 1; i < len(ema1); i++ {
		ema3[i] = alpha*ema2[i] + (1.0-alpha)*ema3[i-1]
	}

	// Calculate TEMA: 3*EMA1 - 3*EMA2 + EMA3
	tema := make([]float64, len(ema1))
	for i := range ema1 {
		tema[i] = 3*ema1[i] - 3*ema2[i] + ema3[i]
	}

	return tema, nil
}

// ===========================================================================
// Kaufman Adaptive Moving Average (KAMA)
// ===========================================================================

type KAMA struct {
	BaseIndicator
	window     int
	fastPeriod int
	slowPeriod int
}

func NewKAMA(parameters map[string]any) (*KAMA, error) {
	kama := &KAMA{
		BaseIndicator: BaseIndicator{
			code:        "KAMA",
			title:       "Kaufman Adaptive Moving Average",
			description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market volatility, using a fast EMA during trending periods and a slow EMA during sideways markets.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for KAMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
				{
					Name:        "fastPeriod",
					Type:        ParamInt,
					Title:       "Fast Period",
					Description: "Number of bars for fast EMA calculation in KAMA",
					Default:     2,
					Min:         1,
					Max:         500,
					Step:        1,
				},
				{
					Name:        "slowPeriod",
					Type:        ParamInt,
					Title:       "Slow Period",
					Description: "Number of bars for slow EMA calculation in KAMA",
					Default:     30,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := kama.ValidateAndFillParameters(kama.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	kama.window = parameters["window"].(int)
	kama.fastPeriod = parameters["fastPeriod"].(int)
	kama.slowPeriod = parameters["slowPeriod"].(int)

	return kama, nil
}

func (i *KAMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window
	fastEMA := float64(i.fastPeriod)
	slowEMA := float64(i.slowPeriod)

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate KAMA: have %d, need %d", n, window)
	}

	kama := make([]float64, n-window+1)

	// Initialize KAMA with the first value
	kama[0] = values[window-1]

	// Calculate KAMA for the rest of the values
	for i := window; i < n; i++ {
		idx := i - window + 1

		// Calculate efficiency ratio
		change := math.Abs(values[i] - values[i-window])
		volatility := 0.0
		for j := 0; j < window; j++ {
			volatility += math.Abs(values[i-j] - values[i-j-1])
		}

		var er float64
		if volatility != 0 {
			er = change / volatility
		}

		// Calculate smoothing constant
		fastSC := 2.0 / (fastEMA + 1.0)
		slowSC := 2.0 / (slowEMA + 1.0)
		sc := er*(fastSC-slowSC) + slowSC

		// Calculate KAMA
		kama[idx] = kama[idx-1] + sc*sc*(values[i]-kama[idx-1])
	}

	return kama, nil
}

// ===========================================================================
// Triangular Moving Average (TMA)
// ===========================================================================

type TMA struct {
	BaseIndicator
	window int
}

func NewTMA(parameters map[string]any) (*TMA, error) {
	tma := &TMA{
		BaseIndicator: BaseIndicator{
			code:        "TMA",
			title:       "Triangular Moving Average",
			description: "The Triangular Moving Average (TMA) applies a triangular weighting function to the data, giving more weight to the middle values in the window.",
			category:    "trend",
			tags:        []string{"trend", "moving average", "triangular"},
			parameters:  parameters,
			paramDefs: []ParameterDefinition{
				{
					Name:        "window",
					Type:        ParamInt,
					Title:       "Window",
					Description: "Number of bars for TMA calculation",
					Default:     20,
					Min:         1,
					Max:         500,
					Step:        1,
				},
			},
		},
	}

	// Validate parameters and fill in defaults
	parameters, err := tma.ValidateAndFillParameters(tma.paramDefs, parameters)
	if err != nil {
		return nil, err
	}

	// Unpack parameters
	tma.window = parameters["window"].(int)

	return tma, nil
}

func (i *TMA) Calculate(values []float64) ([]float64, error) {
	// Unpack parameters
	window := i.window

	n := len(values)
	if n < window {
		return nil, fmt.Errorf("not enough values to calculate TMA: have %d, need %d", n, window)
	}

	// Calculate triangular weights
	weights := make([]float64, window)
	totalWeight := 0.0

	// Create triangular weights (1, 2, 3, ..., window/2, window/2, ..., 3, 2, 1)
	mid := window / 2
	for i := 0; i < window; i++ {
		if i < mid {
			weights[i] = float64(i + 1)
		} else {
			weights[i] = float64(window - i)
		}
		totalWeight += weights[i]
	}

	// Calculate TMA
	tma := make([]float64, n-window+1)
	for i := 0; i <= n-window; i++ {
		sum := 0.0
		for j := 0; j < window; j++ {
			sum += weights[j] * values[i+j]
		}
		tma[i] = sum / totalWeight
	}

	return tma, nil
}
