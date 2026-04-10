package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
)

type Obv struct {
	Base models.Indicator
}

type ObvParameters struct{}

type ObvOutput struct {
	Obv []float64 `json:"obv"`
}

func NewObv() *Obv {
	return &Obv{
		Base: models.Indicator{
			Id:      "obv",
			Name:    "On-Balance Volume",
			Acronym: "OBV",
			Description: `**On-Balance Volume (OBV)** maintains a running total of volume, adding the full bar's volume when the close is **higher** than the prior close and subtracting it when **lower**. A flat close leaves OBV unchanged.

OBV measures cumulative buying versus selling pressure through volume:

- **Rising OBV** with rising price confirms the uptrend
- **Falling OBV** with falling price confirms the downtrend
- **Divergences** — price making new highs while OBV does not — can warn of weakening momentum
- The absolute OBV value is less important than its **direction and slope**

**References**

- [OBV – Investopedia](https://www.investopedia.com/terms/o/onbalancevolume.asp)
- [OBV – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:on_balance_volume_obv)`,
			Category:   "Volume",
			Tags:       []string{"volume", "cumulative", "confirmation"},
			Parameters: models.ExtractParameterSchema[ObvParameters](),
		},
	}
}

// compareClose returns 1 if current > previous, -1 if current < previous, 0 if equal.
func compareClose(current, previous float64) int {
	if current > previous {
		return 1
	}
	if current < previous {
		return -1
	}
	return 0
}

// calcObvStep computes the OBV value at a single step given the previous OBV,
// the close comparison direction, and the current volume.
func calcObvStep(prevObv float64, direction int, volume float64) float64 {
	switch direction {
	case 1:
		return prevObv + volume
	case -1:
		return prevObv - volume
	default:
		return prevObv
	}
}

// Run calculates the On-Balance Volume indicator.
// Requires at least 2 candlesticks.
// OBV[0] = 0 (baseline). OBV[i] accumulates from there.
func (o *Obv) Run(_ ObvParameters, candlesticks []models.CandleStick) (*ObvOutput, error) {
	n := len(candlesticks)
	if n < 2 {
		return nil, pkg.ErrInsufficientCandles
	}

	obv := make([]float64, n)
	obv[0] = 0

	for i := 1; i < n; i++ {
		direction := compareClose(candlesticks[i].Close, candlesticks[i-1].Close)
		obv[i] = calcObvStep(obv[i-1], direction, candlesticks[i].Volume)
	}

	return &ObvOutput{Obv: obv}, nil
}
