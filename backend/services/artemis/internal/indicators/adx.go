package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
)

type Adx struct {
	Base models.Indicator
}

type AdxParameters struct {
	Period int `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"14"`
}

type AdxOutput struct {
	Adx     []float64 `json:"adx"`
	PlusDI  []float64 `json:"plus_di"`
	MinusDI []float64 `json:"minus_di"`
}

func NewAdx() *Adx {
	return &Adx{
		Base: models.Indicator{
			Id:      "adx",
			Name:    "Average Directional Index",
			Acronym: "ADX",
			Description: `**Average Directional Index (ADX)** measures **trend strength** on a 0–100 scale without indicating direction. It is derived from smoothed directional movement indicators (+DI and -DI).

Common interpretation:

- ADX **below 20** suggests a weak or absent trend (range-bound)
- ADX **above 25** indicates a developing trend
- ADX **above 40** signals a strong trend
- **+DI above -DI** implies bullish pressure; **-DI above +DI** implies bearish pressure
- ADX itself only measures strength — use +DI/-DI for direction

**References**

- [ADX – Investopedia](https://www.investopedia.com/terms/a/adx.asp)
- [ADX – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:average_directional_index_adx)`,
			Category:   "Trend",
			Tags:       []string{"trend", "strength", "directional-movement"},
			Parameters: models.ExtractParameterSchema[AdxParameters](),
		},
	}
}

// calcDirectionalMovement computes +DM and -DM arrays from candlestick data.
// +DM = max(high[i] - high[i-1], 0) when up-move > down-move, else 0.
// -DM = max(low[i-1] - low[i], 0) when down-move > up-move, else 0.
// Index 0 is undefined (0).
func calcDirectionalMovement(candlesticks []models.CandleStick) (plusDM, minusDM []float64) {
	n := len(candlesticks)
	plusDM = make([]float64, n)
	minusDM = make([]float64, n)

	for i := 1; i < n; i++ {
		upMove := candlesticks[i].High - candlesticks[i-1].High
		downMove := candlesticks[i-1].Low - candlesticks[i].Low

		if upMove > downMove && upMove > 0 {
			plusDM[i] = upMove
		}
		if downMove > upMove && downMove > 0 {
			minusDM[i] = downMove
		}
	}
	return plusDM, minusDM
}

// calcTrueRange computes the true range for each bar.
// TR[i] = max(high-low, |high - prevClose|, |low - prevClose|).
// Index 0 is 0.
func calcTrueRange(candlesticks []models.CandleStick) []float64 {
	n := len(candlesticks)
	tr := make([]float64, n)
	for i := 1; i < n; i++ {
		high := candlesticks[i].High
		low := candlesticks[i].Low
		prevClose := candlesticks[i-1].Close
		tr[i] = math.Max(high-low, math.Max(math.Abs(high-prevClose), math.Abs(low-prevClose)))
	}
	return tr
}

// wilderSmooth applies Wilder's smoothing: seed = sum of first period values (indices 1..period),
// then smooth[i] = smooth[i-1] - smooth[i-1]/period + values[i].
// Returns a slice of length n with indices 0..period-1 as 0.
func wilderSmooth(values []float64, period int) []float64 {
	n := len(values)
	smoothed := make([]float64, n)

	// Seed: sum of first period values (indices 1..period)
	sum := 0.0
	for i := 1; i <= period; i++ {
		sum += values[i]
	}
	smoothed[period] = sum

	for i := period + 1; i < n; i++ {
		smoothed[i] = smoothed[i-1] - smoothed[i-1]/float64(period) + values[i]
	}
	return smoothed
}

// calcDI computes directional indicator: DI = (smoothedDM / smoothedTR) * 100.
// Returns 0 when smoothedTR is 0.
func calcDI(smoothedDM, smoothedTR []float64) []float64 {
	n := len(smoothedDM)
	di := make([]float64, n)
	for i := 0; i < n; i++ {
		if smoothedTR[i] == 0 {
			di[i] = 0
		} else {
			di[i] = (smoothedDM[i] / smoothedTR[i]) * 100
		}
	}
	return di
}

// calcDX computes directional index: DX = |+DI - -DI| / (+DI + -DI) * 100.
// Returns 0 when sum is 0.
func calcDX(plusDI, minusDI []float64) []float64 {
	n := len(plusDI)
	dx := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := plusDI[i] + minusDI[i]
		if sum == 0 {
			dx[i] = 0
		} else {
			dx[i] = math.Abs(plusDI[i]-minusDI[i]) / sum * 100
		}
	}
	return dx
}

// Run calculates the ADX indicator.
// Requires at least 2*period + 1 candles.
// +DI/-DI valid from index period, ADX valid from index 2*period.
func (a *Adx) Run(parameters AdxParameters, candlesticks []models.CandleStick) (*AdxOutput, error) {
	n := len(candlesticks)
	if n < 2*parameters.Period+1 {
		return nil, pkg.ErrInsufficientCandles
	}

	period := parameters.Period

	// Step 1: Directional movement and true range
	plusDM, minusDM := calcDirectionalMovement(candlesticks)
	tr := calcTrueRange(candlesticks)

	// Step 2: Wilder-smooth TR, +DM, -DM
	smoothedTR := wilderSmooth(tr, period)
	smoothedPlusDM := wilderSmooth(plusDM, period)
	smoothedMinusDM := wilderSmooth(minusDM, period)

	// Step 3: +DI and -DI
	plusDI := calcDI(smoothedPlusDM, smoothedTR)
	minusDI := calcDI(smoothedMinusDM, smoothedTR)

	// Step 4: DX
	dx := calcDX(plusDI, minusDI)

	// Step 5: ADX = Wilder-smoothed DX, seeded at index 2*period
	adx := make([]float64, n)
	sum := 0.0
	for i := period; i < 2*period; i++ {
		sum += dx[i]
	}
	adx[2*period] = sum / float64(period)

	for i := 2*period + 1; i < n; i++ {
		adx[i] = (adx[i-1]*float64(period-1) + dx[i]) / float64(period)
	}

	return &AdxOutput{Adx: adx, PlusDI: plusDI, MinusDI: minusDI}, nil
}
