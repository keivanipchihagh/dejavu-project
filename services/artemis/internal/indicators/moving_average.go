package indicators

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// ===========================================================================
// Exponential Moving Average (EMA)
// ===========================================================================

type EMAParams struct {
	Period int `json:"period"`
}

type EMA struct {
	indicator
	params EMAParams
}

func NewEMA(params EMAParams) (*EMA, error) {
	ema := &EMA{
		indicator: indicator{
			Name:        "Exponential Moving Average",
			Acronym:     "EMA",
			Description: "The Exponential Moving Average (EMA) applies exponentially decreasing weights to past data, giving more significance to recent observations while capturing trends with less lag than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "exponential"},
		},
		params: params,
	}

	return ema, nil
}

func (i *EMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period {
		return nil, fmt.Errorf("not enough values to calculate EMA: have %d, need %d", n, i.params.Period)
	}

	// Preallocate result slice: one EMA per position after the initial window.
	ema := make([]decimal.Decimal, n-i.params.Period+1)

	// Initialize the first EMA value as a simple average of the first window.
	sum := decimal.Zero
	for j := 0; j < i.params.Period; j++ {
		sum = sum.Add(values[j])
	}
	ema[0] = sum.Div(decimal.NewFromInt(int64(i.params.Period)))

	// Smoothing factor
	alpha := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(i.params.Period)).Add(decimal.NewFromInt(1)))

	// Compute EMA for the rest of the values
	for iVal := i.params.Period; iVal < n; iVal++ {
		idx := iVal - i.params.Period + 1
		ema[idx] = alpha.Mul(values[iVal]).Add(decimal.NewFromInt(1).Sub(alpha).Mul(ema[idx-1]))
	}

	return ema, nil
}

// ===========================================================================
// Simple Moving Average (SMA)
// ===========================================================================

type SMAParams struct {
	Period int `json:"period"`
}

type SMA struct {
	indicator
	params SMAParams
}

func NewSMA(params SMAParams) (*SMA, error) {
	sma := &SMA{
		indicator: indicator{
			Name:        "Simple Moving Average",
			Acronym:     "SMA",
			Description: "The Simple Moving Average (SMA) computes the unweighted mean of the last N values, smoothing out noise to highlight the underlying trend.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average"},
		},
		params: params,
	}

	return sma, nil
}

func (i *SMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	if len(values) < period {
		return nil, fmt.Errorf("not enough values to calculate SMA: have %d, need %d", len(values), period)
	}

	// Preallocate result slice: one average per full window.
	sma := make([]decimal.Decimal, len(values)-period+1)

	// Compute the sum of the first window.
	sum := decimal.Zero
	for j := 0; j < period; j++ {
		sum = sum.Add(values[j])
	}
	sma[0] = sum.Div(decimal.NewFromInt(int64(period)))

	// Slide the window across the rest of the values.
	for j := period; j < len(values); j++ {
		sum = sum.Add(values[j]).Sub(values[j-period])
		sma[j-period+1] = sum.Div(decimal.NewFromInt(int64(period)))
	}

	return sma, nil
}

// ===========================================================================
// Weighted Moving Average (WMA)
// ===========================================================================

type WMAParams struct {
	Period int `json:"period"`
}

type WMA struct {
	indicator
	params WMAParams
}

func NewWMA(params WMAParams) (*WMA, error) {
	wma := &WMA{
		indicator: indicator{
			Name:        "Weighted Moving Average",
			Acronym:     "WMA",
			Description: "The Weighted Moving Average (WMA) assigns linearly increasing weights to the last N values, giving more importance to recent data while smoothing noise.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "weighted"},
		},
		params: params,
	}
	return wma, nil
}

func (i *WMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate WMA: have %d, need %d", n, period)
	}

	// Preallocate result slice: one average per full window.
	wma := make([]decimal.Decimal, n-period+1)

	// Denominator is the sum of weights 1+2+...+period
	denom := decimal.NewFromInt(int64(period * (period + 1) / 2))

	// Compute WMA for each window
	for idx := 0; idx <= n-period; idx++ {
		sum := decimal.Zero
		for j := 0; j < period; j++ {
			weight := decimal.NewFromInt(int64(j + 1))
			sum = sum.Add(weight.Mul(values[idx+j]))
		}
		wma[idx] = sum.Div(denom)
	}

	return wma, nil
}

// ===========================================================================
// Hull Moving Average (HMA)
// ===========================================================================

type HMAParams struct {
	Period int `json:"period"`
}

type HMA struct {
	indicator
	params HMAParams
}

func NewHMA(params HMAParams) (*HMA, error) {
	hma := &HMA{
		indicator: indicator{
			Name:        "Hull Moving Average",
			Acronym:     "HMA",
			Description: "The Hull Moving Average (HMA) reduces lag while maintaining smoothness by using weighted moving averages and square root calculations.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "hull"},
		},
		params: params,
	}
	return hma, nil
}

func (i *HMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate HMA: have %d, need %d", n, period)
	}

	// Internal WMA calculation function to avoid code duplication
	calculateWMA := func(data []decimal.Decimal, w int) []decimal.Decimal {
		wma := make([]decimal.Decimal, len(data)-w+1)
		denom := decimal.NewFromInt(int64(w * (w + 1) / 2))
		for idx := 0; idx <= len(data)-w; idx++ {
			sum := decimal.Zero
			for j := 0; j < w; j++ {
				weight := decimal.NewFromInt(int64(j + 1))
				sum = sum.Add(weight.Mul(data[idx+j]))
			}
			wma[idx] = sum.Div(denom)
		}
		return wma
	}

	halfPeriod := period / 2
	// Calculate square root using integer math since period is typically small
	sqrtPeriod := 1
	for sqrtPeriod*sqrtPeriod <= period {
		sqrtPeriod++
	}
	sqrtPeriod--

	wmaHalf := calculateWMA(values, halfPeriod)
	wmaFull := calculateWMA(values, period)

	// Align lengths
	diff := len(wmaHalf) - len(wmaFull)
	rawHMA := make([]decimal.Decimal, len(wmaFull))
	for j := range rawHMA {
		rawHMA[j] = decimal.NewFromInt(2).Mul(wmaHalf[j+diff]).Sub(wmaFull[j])
	}

	hma := calculateWMA(rawHMA, sqrtPeriod)
	return hma, nil
}

// ===========================================================================
// Double Exponential Moving Average (DEMA)
// ===========================================================================

type DEMAParams struct {
	Period int `json:"period"`
}

type DEMA struct {
	indicator
	params DEMAParams
}

func NewDEMA(params DEMAParams) (*DEMA, error) {
	dema := &DEMA{
		indicator: indicator{
			Name:        "Double Exponential Moving Average",
			Acronym:     "DEMA",
			Description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice and subtracting the lag, providing faster response to price changes.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "double exponential"},
		},
		params: params,
	}
	return dema, nil
}

func (i *DEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate DEMA: have %d, need %d", n, period)
	}

	// Internal EMA calculation function
	calculateEMA := func(data []decimal.Decimal, p int) []decimal.Decimal {
		ema := make([]decimal.Decimal, len(data)-p+1)
		sum := decimal.Zero
		for j := 0; j < p; j++ {
			sum = sum.Add(data[j])
		}
		ema[0] = sum.Div(decimal.NewFromInt(int64(p)))
		alpha := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(p)).Add(decimal.NewFromInt(1)))
		for iVal := p; iVal < len(data); iVal++ {
			idx := iVal - p + 1
			ema[idx] = alpha.Mul(data[iVal]).Add(decimal.NewFromInt(1).Sub(alpha).Mul(ema[idx-1]))
		}
		return ema
	}

	ema1 := calculateEMA(values, period)
	ema2 := calculateEMA(ema1, period)

	// Align lengths
	diff := len(ema1) - len(ema2)
	dema := make([]decimal.Decimal, len(ema2))
	for j := range dema {
		dema[j] = decimal.NewFromInt(2).Mul(ema1[j+diff]).Sub(ema2[j])
	}

	return dema, nil
}

// ===========================================================================
// Triple Exponential Moving Average (TEMA)
// ===========================================================================

type TEMAParams struct {
	Period int `json:"period"`
}

type TEMA struct {
	indicator
	params TEMAParams
}

func NewTEMA(params TEMAParams) (*TEMA, error) {
	tema := &TEMA{
		indicator: indicator{
			Name:        "Triple Exponential Moving Average",
			Acronym:     "TEMA",
			Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag, providing even faster response to price changes than DEMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triple exponential"},
		},
		params: params,
	}

	return tema, nil
}

func (i *TEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate TEMA: have %d, need %d", n, period)
	}

	// Internal EMA calculation function
	calculateEMA := func(data []decimal.Decimal, p int) []decimal.Decimal {
		ema := make([]decimal.Decimal, len(data)-p+1)
		sum := decimal.Zero
		for j := 0; j < p; j++ {
			sum = sum.Add(data[j])
		}
		ema[0] = sum.Div(decimal.NewFromInt(int64(p)))
		alpha := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(p)).Add(decimal.NewFromInt(1)))
		for iVal := p; iVal < len(data); iVal++ {
			idx := iVal - p + 1
			ema[idx] = alpha.Mul(data[iVal]).Add(decimal.NewFromInt(1).Sub(alpha).Mul(ema[idx-1]))
		}
		return ema
	}

	ema1 := calculateEMA(values, period)
	ema2 := calculateEMA(ema1, period)
	ema3 := calculateEMA(ema2, period)

	// Align lengths
	diff1 := len(ema1) - len(ema3)
	diff2 := len(ema2) - len(ema3)
	tema := make([]decimal.Decimal, len(ema3))

	for j := range tema {
		tema[j] = decimal.NewFromInt(3).Mul(ema1[j+diff1]).Sub(decimal.NewFromInt(3).Mul(ema2[j+diff2])).Add(ema3[j])
	}

	return tema, nil
}

// ===========================================================================
// Kaufman Adaptive Moving Average (KAMA)
// ===========================================================================

type KAMAParams struct {
	Period     int `json:"period"`
	FastPeriod int `json:"fast_period"`
	SlowPeriod int `json:"slow_period"`
}

type KAMA struct {
	indicator
	params KAMAParams
}

func NewKAMA(params KAMAParams) (*KAMA, error) {
	kama := &KAMA{
		indicator: indicator{
			Name:        "Kaufman Adaptive Moving Average",
			Acronym:     "KAMA",
			Description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market volatility, using a fast EMA during trending periods and a slow EMA during sideways markets.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
		},
		params: params,
	}

	return kama, nil
}

func (i *KAMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	fastPeriod := i.params.FastPeriod
	slowPeriod := i.params.SlowPeriod

	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate KAMA: have %d, need %d", n, period)
	}

	kama := make([]decimal.Decimal, n-period+1)
	if len(kama) == 0 {
		return kama, nil
	}

	// Initialize KAMA with the first value
	kama[0] = values[period-1]

	fastSC := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(fastPeriod)).Add(decimal.NewFromInt(1)))
	slowSC := decimal.NewFromInt(2).Div(decimal.NewFromInt(int64(slowPeriod)).Add(decimal.NewFromInt(1)))

	// Calculate KAMA for the rest of the values
	for j := period; j < n; j++ {
		idx := j - period + 1

		// Calculate efficiency ratio
		change := values[j].Sub(values[j-period]).Abs()
		volatility := decimal.Zero
		for k := 0; k < period; k++ {
			volatility = volatility.Add(values[j-k].Sub(values[j-k-1]).Abs())
		}

		var er decimal.Decimal
		if !volatility.Equal(decimal.Zero) {
			er = change.Div(volatility)
		}

		// Calculate smoothing constant
		sc := er.Mul(fastSC.Sub(slowSC)).Add(slowSC)
		sc = sc.Mul(sc) // Square it

		// Calculate KAMA
		kama[idx] = kama[idx-1].Add(sc.Mul(values[j].Sub(kama[idx-1])))
	}

	return kama, nil
}

// ===========================================================================
// Triangular Moving Average (TMA)
// ===========================================================================

type TMAParams struct {
	Period int `json:"period"`
}

type TMA struct {
	indicator
	params TMAParams
}

func NewTMA(params TMAParams) (*TMA, error) {
	tma := &TMA{
		indicator: indicator{
			Name:        "Triangular Moving Average",
			Acronym:     "TMA",
			Description: "The Triangular Moving Average (TMA) applies a triangular weighting function to the data, giving more weight to the middle values in the window.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triangular"},
		},
		params: params,
	}

	return tma, nil
}

func (i *TMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	period := i.params.Period
	n := len(values)
	if n < period {
		return nil, fmt.Errorf("not enough values to calculate TMA: have %d, need %d", n, period)
	}

	// Calculate triangular weights
	weights := make([]decimal.Decimal, period)
	totalWeight := decimal.Zero

	mid := (period + 1) / 2
	for j := 0; j < period; j++ {
		if j < mid {
			weights[j] = decimal.NewFromInt(int64(j + 1))
		} else {
			weights[j] = decimal.NewFromInt(int64(period - j))
		}
		totalWeight = totalWeight.Add(weights[j])
	}

	// Calculate TMA
	tma := make([]decimal.Decimal, n-period+1)
	for j := 0; j <= n-period; j++ {
		sum := decimal.Zero
		for k := 0; k < period; k++ {
			sum = sum.Add(weights[k].Mul(values[j+k]))
		}
		tma[j] = sum.Div(totalWeight)
	}

	return tma, nil
}
