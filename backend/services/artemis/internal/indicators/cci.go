package indicators

import (
	"math"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Cci struct {
	Base models.Indicator
}

type CciParameters struct {
	Period int `json:"period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"20"`
}

type CciOutput struct {
	Cci []float64 `json:"cci"`
}

func NewCci() *Cci {
	return &Cci{
		Base: models.Indicator{
			Id:          "cci",
			Name:        "Commodity Channel Index",
			Acronym:     "CCI",
			Description: `**Commodity Channel Index (CCI)** uses **typical price** — (high + low + close) / 3 — and compares the current bar's typical price to the average over the lookback. The difference is normalized by the **mean absolute deviation** and a constant (0.015) so most values fall in a bounded range around zero.

CCI measures how unusually high or low today's typical price is versus its recent central tendency:

- Readings above **+100** suggest strength
- Readings below **-100** suggest weakness
- Crossing back toward **zero** can indicate mean reversion or fading impulse
- CCI can stay elevated in strong trends — context and confirmation matter

**References**

- [CCI – Investopedia](https://www.investopedia.com/terms/c/commoditychannelindex.asp)
- [CCI – StockCharts](https://school.stockcharts.com/doku.php?id=technical_indicators:commodity_channel_index_cci)`,
			Category:    "Momentum",
			Tags:        []string{"momentum", "oscillator", "cyclical"},
			Parameters:  models.ExtractParameterSchema[CciParameters](),
		},
	}
}

// Run calculates the Commodity Channel Index.
// TP = (High + Low + Close) / 3.
// CCI = (TP - SMA(TP)) / (0.015 * Mean Deviation).
// Indices 0..period-2 are 0.
func (c *Cci) Run(parameters CciParameters, candlesticks []models.CandleStick) (*CciOutput, error) {
	n := len(candlesticks)
	if n < parameters.Period {
		return nil, pkg.ErrInsufficientCandles
	}

	highs, err := utils.ExtractFieldValues(candlesticks, utils.FieldHigh)
	if err != nil {
		return nil, err
	}
	lows, err := utils.ExtractFieldValues(candlesticks, utils.FieldLow)
	if err != nil {
		return nil, err
	}
	closes, err := utils.ExtractFieldValues(candlesticks, utils.FieldClose)
	if err != nil {
		return nil, err
	}

	// Typical price
	tp := make([]float64, n)
	for j := range n {
		tp[j] = (highs[j] + lows[j] + closes[j]) / 3.0
	}

	cci := make([]float64, n)
	for j := parameters.Period - 1; j < n; j++ {
		window := tp[j-parameters.Period+1 : j+1]
		mean := utils.Average(window)

		// Mean deviation
		md := 0.0
		for _, v := range window {
			md += math.Abs(v - mean)
		}
		md /= float64(parameters.Period)

		if md == 0 {
			cci[j] = 0
		} else {
			cci[j] = (tp[j] - mean) / (0.015 * md)
		}
	}

	return &CciOutput{Cci: cci}, nil
}
