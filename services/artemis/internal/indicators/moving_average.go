package indicators

import (
	"math"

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
		return make([]decimal.Decimal, 0), nil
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
		return make([]decimal.Decimal, 0), nil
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
			Description: "The Weighted Moving Average (WMA) assigns different weights to data points, with more recent data receiving higher weights, providing a more responsive indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "weighted"},
		},
		params: params,
	}

	return wma, nil
}

func (i *WMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	wma := make([]decimal.Decimal, n-period+1)

	// Calculate weights
	weightSum := decimal.Zero
	for j := 1; j <= period; j++ {
		weightSum = weightSum.Add(decimal.NewFromInt(int64(j)))
	}

	// Calculate WMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weight := decimal.NewFromInt(int64(k + 1))
			weightedSum = weightedSum.Add(values[j+k].Mul(weight))
		}
		wma[j] = weightedSum.Div(weightSum)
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
			Tags:        []string{"trend", "moving average", "hull", "low lag"},
		},
		params: params,
	}

	return hma, nil
}

func (i *HMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate WMA with period/2
	halfPeriod := period / 2
	if halfPeriod < 1 {
		halfPeriod = 1
	}

	wmaHalf, err := NewWMA(WMAParams{Period: halfPeriod})
	if err != nil {
		return nil, err
	}

	wmaHalfResult, err := wmaHalf.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate WMA with full period
	wmaFull, err := NewWMA(WMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	wmaFullResult, err := wmaFull.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate raw HMA: 2 * WMA(period/2) - WMA(period)
	rawHMA := make([]decimal.Decimal, len(wmaHalfResult))
	for j := range rawHMA {
		if j < len(wmaFullResult) {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2)).Sub(wmaFullResult[j])
		} else {
			rawHMA[j] = wmaHalfResult[j].Mul(decimal.NewFromInt(2))
		}
	}

	// Calculate final HMA using WMA with sqrt(period)
	sqrtPeriod := int(math.Sqrt(float64(period)))
	if sqrtPeriod < 1 {
		sqrtPeriod = 1
	}

	wmaSqrt, err := NewWMA(WMAParams{Period: sqrtPeriod})
	if err != nil {
		return nil, err
	}

	return wmaSqrt.Calculate(rawHMA)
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
			Description: "The Double Exponential Moving Average (DEMA) reduces lag by applying EMA twice, providing a more responsive trend indicator.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "double exponential", "low lag"},
		},
		params: params,
	}

	return dema, nil
}

func (i *DEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate first EMA
	ema1, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema1Result, err := ema1.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate second EMA on the first EMA result
	ema2, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema2Result, err := ema2.Calculate(ema1Result)
	if err != nil {
		return nil, err
	}

	// Calculate DEMA: 2 * EMA1 - EMA2
	dema := make([]decimal.Decimal, len(ema2Result))
	for j := range dema {
		ema1Idx := len(ema1Result) - len(ema2Result) + j
		dema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(2)).Sub(ema2Result[j])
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
			Description: "The Triple Exponential Moving Average (TEMA) applies EMA three times to further reduce lag while maintaining smoothness.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triple exponential", "low lag"},
		},
		params: params,
	}

	return tema, nil
}

func (i *TEMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate first EMA
	ema1, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema1Result, err := ema1.Calculate(values)
	if err != nil {
		return nil, err
	}

	// Calculate second EMA on the first EMA result
	ema2, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema2Result, err := ema2.Calculate(ema1Result)
	if err != nil {
		return nil, err
	}

	// Calculate third EMA on the second EMA result
	ema3, err := NewEMA(EMAParams{Period: period})
	if err != nil {
		return nil, err
	}

	ema3Result, err := ema3.Calculate(ema2Result)
	if err != nil {
		return nil, err
	}

	// Calculate TEMA: 3 * EMA1 - 3 * EMA2 + EMA3
	tema := make([]decimal.Decimal, len(ema3Result))
	for j := range tema {
		ema1Idx := len(ema1Result) - len(ema3Result) + j
		ema2Idx := len(ema2Result) - len(ema3Result) + j
		tema[j] = ema1Result[ema1Idx].Mul(decimal.NewFromInt(3)).Sub(ema2Result[ema2Idx].Mul(decimal.NewFromInt(3))).Add(ema3Result[j])
	}

	return tema, nil
}

// ===========================================================================
// Kaufman Adaptive Moving Average (KAMA)
// ===========================================================================

type KAMAParams struct {
	Period int `json:"period"`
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
			Description: "The Kaufman Adaptive Moving Average (KAMA) adapts to market conditions by adjusting its smoothing factor based on market efficiency.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "adaptive", "kaufman"},
		},
		params: params,
	}

	return kama, nil
}

func (i *KAMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Preallocate result slice
	kama := make([]decimal.Decimal, n-period+1)

	// Initialize first KAMA value as SMA
	sum := decimal.Zero
	for j := 0; j < period; j++ {
		sum = sum.Add(values[j])
	}
	kama[0] = sum.Div(decimal.NewFromInt(int64(period)))

	// Calculate KAMA for subsequent values
	for j := period; j < n; j++ {
		idx := j - period + 1

		// Calculate efficiency ratio
		change := values[j].Sub(values[j-period])
		volatility := decimal.Zero
		for k := 0; k < period; k++ {
			volatility = volatility.Add(values[j-k].Sub(values[j-k-1]).Abs())
		}

		var efficiencyRatio decimal.Decimal
		if volatility.Equal(decimal.Zero) {
			efficiencyRatio = decimal.Zero
		} else {
			efficiencyRatio = change.Abs().Div(volatility)
		}

		// Calculate smoothing constant
		fastSC := decimal.NewFromFloat(2.0 / (2.0 + 1.0))  // 2/(2+1) = 0.6667
		slowSC := decimal.NewFromFloat(2.0 / (30.0 + 1.0)) // 2/(30+1) = 0.0645
		smoothingConstant := efficiencyRatio.Mul(fastSC.Sub(slowSC)).Add(slowSC)

		// Calculate KAMA
		kama[idx] = kama[idx-1].Add(smoothingConstant.Mul(values[j].Sub(kama[idx-1])))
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
			Description: "The Triangular Moving Average (TMA) applies a triangular weighting to data points, providing a smoother indicator than SMA.",
			Category:    "trend",
			Tags:        []string{"trend", "moving average", "triangular"},
		},
		params: params,
	}

	return tma, nil
}

func (i *TMA) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	period := i.params.Period
	if n < period {
		return make([]decimal.Decimal, 0), nil
	}

	// Calculate triangular weights
	weights := make([]decimal.Decimal, period)
	totalWeight := decimal.Zero

	// Create triangular weights (1, 2, 3, ..., period/2, period/2, ..., 3, 2, 1)
	midPoint := period / 2
	for j := 0; j < period; j++ {
		if j < midPoint {
			weights[j] = decimal.NewFromInt(int64(j + 1))
		} else {
			weights[j] = decimal.NewFromInt(int64(period - j))
		}
		totalWeight = totalWeight.Add(weights[j])
	}

	// Preallocate result slice
	tma := make([]decimal.Decimal, n-period+1)

	// Calculate TMA for each position
	for j := 0; j <= n-period; j++ {
		weightedSum := decimal.Zero
		for k := 0; k < period; k++ {
			weightedSum = weightedSum.Add(values[j+k].Mul(weights[k]))
		}
		tma[j] = weightedSum.Div(totalWeight)
	}

	return tma, nil
}
