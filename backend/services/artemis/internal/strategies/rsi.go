package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type Rsi struct {
	RsiParameters
	models.Strategy
	indicator *indicators.Rsi
}

type RsiParameters struct {
	indicators.RsiParameters
	OverboughtThreshold float64 `json:"overbought_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"70"`
	OversoldThreshold   float64 `json:"oversold_threshold" validate:"gt=0" min:"0" max:"100" step:"0.1" default:"30"`
}

func NewRsi() *Rsi {
	return &Rsi{
		indicator: indicators.NewRsi(),
		Strategy: models.Strategy{
			Id:          "rsi",
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: `**RSI Strategy** generates trading signals based on the **Relative Strength Index** crossing overbought and oversold thresholds.

**Signal logic:**

- **Buy** when RSI crosses below the **oversold** level (default 30) — price may be undervalued
- **Sell** when RSI crosses above the **overbought** level (default 70) — price may be overextended

This is a **mean-reversion** approach that works best in range-bound markets. In strong trending markets, RSI can remain overbought or oversold for extended periods.

**References**

- [RSI Trading Strategy – Investopedia](https://www.investopedia.com/terms/r/rsi.asp)`,
			Category:    "Momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
			Parameters:  models.ExtractParameterSchema[RsiParameters](),
		},
	}
}

func (s *Rsi) Run(parameters RsiParameters, candlesticks []models.CandleStick) ([]models.Signal, error) {
	// Calculate the RSI values using the indicator
	rsiOutput, err := s.indicator.Run(parameters.RsiParameters, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate RSI: %w", err)
	}

	signals := make([]models.Signal, 0, len(rsiOutput.Rsi))

	// Start from the period index since RSI is only valid from there
	for i := parameters.Period; i < len(candlesticks); i++ {
		candlestick := candlesticks[i]
		rsiValue := rsiOutput.Rsi[i]

		var orderSide models.OrderSide
		var createSignal bool

		// Sell signal (overbought)
		if rsiValue > parameters.OverboughtThreshold {
			orderSide = models.OrderSideSell
			createSignal = true
		} else if rsiValue < parameters.OversoldThreshold {
			// Buy signal (oversold)
			orderSide = models.OrderSideBuy
			createSignal = true
		}

		// Create a signal
		if createSignal {
			price, err := utils.ExtractFieldValue(candlesticks[i], parameters.Field)
			if err != nil {
				return nil, err
			}
			signal, err := models.NewSignal(price, orderSide, candlestick.Timestamp)
			if err != nil {
				return nil, fmt.Errorf("failed to create signal: %w", err)
			}
			signals = append(signals, *signal)
		}
	}

	return signals, nil
}
