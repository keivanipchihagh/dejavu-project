package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type BbandsBreakout struct {
	BbandsBreakoutParameters
	models.Strategy
	indicator *indicators.Bbands
}

type BbandsBreakoutParameters struct {
	indicators.BbandsParameters
}

func NewBbandsBreakout() *BbandsBreakout {
	return &BbandsBreakout{
		indicator: indicators.NewBbands(),
		Strategy: models.Strategy{
			Id:      "bbands_breakout",
			Name:    "Bollinger Bands Breakout",
			Acronym: "BB-BO",
			Description: `**Bollinger Bands Breakout Strategy** generates mean-reversion signals when price touches or crosses the Bollinger Bands.

**Signal logic:**

- **Buy** when the price crosses **below** the lower band — price is oversold and may revert to the mean
- **Sell** when the price crosses **above** the upper band — price is overbought and may revert to the mean

This is a **mean-reversion** approach that works best in range-bound markets. In strong trends, price can ride the band for extended periods.

**References**

- [Bollinger Bands Strategy – Investopedia](https://www.investopedia.com/terms/b/bollingerbands.asp)`,
			Category:   "Volatility",
			Tags:       []string{"volatility", "mean-reversion", "bands", "bollinger"},
			Parameters: models.ExtractParameterSchema[BbandsBreakoutParameters](),
		},
	}
}

// checkBandCross determines if price crossed a band boundary between two bars.
// Returns 1 for crossing below lower band (buy signal),
// -1 for crossing above upper band (sell signal), 0 for no cross.
func checkBandCross(prevPrice, currPrice, upper, lower float64) int {
	if currPrice < lower && prevPrice >= lower {
		return 1 // Crossed below lower band → buy
	}
	if currPrice > upper && prevPrice <= upper {
		return -1 // Crossed above upper band → sell
	}
	return 0
}

func (s *BbandsBreakout) Run(parameters BbandsBreakoutParameters, candlesticks []models.CandleStick) ([]models.Signal, error) {
	bbandsOutput, err := s.indicator.Run(parameters.BbandsParameters, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate Bollinger Bands: %w", err)
	}

	// Bands become valid from index period-1. Crossover detection starts one bar after.
	startIdx := parameters.Period

	signals := make([]models.Signal, 0)

	for i := startIdx; i < len(candlesticks); i++ {
		prevPrice, err := utils.ExtractFieldValue(candlesticks[i-1], parameters.Field)
		if err != nil {
			return nil, err
		}
		currPrice, err := utils.ExtractFieldValue(candlesticks[i], parameters.Field)
		if err != nil {
			return nil, err
		}

		cross := checkBandCross(prevPrice, currPrice, bbandsOutput.Upper[i], bbandsOutput.Lower[i])
		if cross == 0 {
			continue
		}

		var side models.OrderSide
		if cross == 1 {
			side = models.OrderSideBuy
		} else {
			side = models.OrderSideSell
		}

		signal, err := models.NewSignal(currPrice, side, candlesticks[i].Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to create signal: %w", err)
		}
		signals = append(signals, *signal)
	}

	return signals, nil
}
