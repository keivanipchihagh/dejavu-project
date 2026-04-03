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
			Description: "Oscillator that measures the deviation of the price from its statistical mean to identify cyclical trends.",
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

	highs := utils.ExtractFieldValues(candlesticks, utils.FieldHigh)
	lows := utils.ExtractFieldValues(candlesticks, utils.FieldLow)
	closes := utils.ExtractFieldValues(candlesticks, utils.FieldClose)

	// Typical price
	tp := make([]float64, n)
	for j := 0; j < n; j++ {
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
