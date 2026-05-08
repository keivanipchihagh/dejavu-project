package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type MacdCrossover struct {
	MacdCrossoverParameters
	models.Strategy
	indicator *indicators.Macd
}

type MacdCrossoverParameters struct {
	indicators.MacdParameters
}

func NewMacdCrossover() *MacdCrossover {
	return &MacdCrossover{
		indicator: indicators.NewMacd(),
		Strategy: models.Strategy{
			Id:      "macd_crossover",
			Name:    "MACD Crossover",
			Acronym: "MACD-X",
			Description: `**MACD Crossover Strategy** generates trading signals when the MACD line crosses the signal line.

**Signal logic:**

- **Buy** when the MACD line crosses **above** the signal line — momentum is shifting bullish
- **Sell** when the MACD line crosses **below** the signal line — momentum is shifting bearish

This is a **trend-following** approach. Signals are only generated after both the MACD and signal lines are valid (after the slow period + signal period warmup).

**References**

- [MACD Trading Strategy – Investopedia](https://www.investopedia.com/terms/m/macd.asp)`,
			Category:   "Trend",
			Tags:       []string{"trend", "momentum", "crossover", "macd"},
			Parameters: models.ExtractParameterSchema[MacdCrossoverParameters](),
		},
	}
}

// detectCrossover checks if a crossover happened between two series at index i.
// Returns 1 for bullish cross (fast crosses above slow), -1 for bearish cross, 0 for no cross.
func detectCrossover(fast, slow []float64, i int) int {
	if i < 1 {
		return 0
	}
	prevDiff := fast[i-1] - slow[i-1]
	currDiff := fast[i] - slow[i]

	if prevDiff <= 0 && currDiff > 0 {
		return 1 // Bullish crossover
	}
	if prevDiff >= 0 && currDiff < 0 {
		return -1 // Bearish crossover
	}
	return 0
}

func (s *MacdCrossover) Run(parameters MacdCrossoverParameters, candlesticks []models.CandleStick) ([]models.Signal, error) {
	macdOutput, err := s.indicator.Run(parameters.MacdParameters, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate MACD: %w", err)
	}

	// Signal line becomes valid at index: slowPeriod - 1 + signalPeriod - 1
	// Crossover detection starts one bar after that
	signalStart := parameters.SlowPeriod - 1 + parameters.SignalPeriod - 1
	startIdx := signalStart + 1

	signals := make([]models.Signal, 0)

	for i := startIdx; i < len(candlesticks); i++ {
		cross := detectCrossover(macdOutput.Macd, macdOutput.Signal, i)
		if cross == 0 {
			continue
		}

		var side models.OrderSide
		if cross == 1 {
			side = models.OrderSideBuy
		} else {
			side = models.OrderSideSell
		}

		price, err := utils.ExtractFieldValue(candlesticks[i], parameters.Field)
		if err != nil {
			return nil, err
		}
		signal, err := models.NewSignal(price, side, candlesticks[i].Timestamp)
		if err != nil {
			return nil, fmt.Errorf("failed to create signal: %w", err)
		}
		signals = append(signals, *signal)
	}

	return signals, nil
}
