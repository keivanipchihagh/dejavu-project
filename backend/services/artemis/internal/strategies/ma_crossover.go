package strategies

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/internal/indicators"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
)

type MaCrossover struct {
	MaCrossoverParameters
	models.Strategy
	sma *indicators.Sma
	ema *indicators.Ema
}

type MaCrossoverParameters struct {
	FastPeriod int             `json:"fast_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"9"`
	SlowPeriod int             `json:"slow_period" validate:"gte=2,lte=200" min:"2" max:"200" step:"1" default:"21"`
	MaType     string          `json:"ma_type" validate:"oneof=sma ema" default:"ema" options:"sma,ema"`
	Field      utils.FieldType `json:"field" validate:"oneof=open high low close volume" default:"close" options:"open,high,low,close,volume"`
}

func NewMaCrossover() *MaCrossover {
	return &MaCrossover{
		sma: indicators.NewSma(),
		ema: indicators.NewEma(),
		Strategy: models.Strategy{
			Id:      "ma_crossover",
			Name:    "Moving Average Crossover",
			Acronym: "MA-X",
			Description: `**Moving Average Crossover Strategy** generates signals when a fast moving average crosses a slow moving average.

**Signal logic:**

- **Buy** when the fast MA crosses **above** the slow MA (golden cross) — uptrend emerging
- **Sell** when the fast MA crosses **below** the slow MA (death cross) — downtrend emerging

Supports both **SMA** and **EMA** types. EMA reacts faster to price changes, while SMA provides smoother signals.

This is a classic **trend-following** approach that captures medium to long-term trend changes.

**References**

- [Moving Average Crossover – Investopedia](https://www.investopedia.com/terms/c/crossover.asp)`,
			Category:   "Trend",
			Tags:       []string{"trend", "crossover", "moving-average", "golden-cross"},
			Parameters: models.ExtractParameterSchema[MaCrossoverParameters](),
		},
	}
}

// calcMaValues computes moving average values using the specified MA type.
func (s *MaCrossover) calcMaValues(maType string, period int, field utils.FieldType, candlesticks []models.CandleStick) ([]float64, error) {
	switch maType {
	case "ema":
		out, err := s.ema.Run(indicators.EmaParameters{Period: period, Field: field}, candlesticks)
		if err != nil {
			return nil, err
		}
		return out.Ema, nil
	default:
		out, err := s.sma.Run(indicators.SmaParameters{Period: period, Field: field}, candlesticks)
		if err != nil {
			return nil, err
		}
		return out.Sma, nil
	}
}

func (s *MaCrossover) Run(parameters MaCrossoverParameters, candlesticks []models.CandleStick) ([]models.Signal, error) {
	if parameters.FastPeriod >= parameters.SlowPeriod {
		return nil, fmt.Errorf("fast_period must be less than slow_period")
	}

	fastMa, err := s.calcMaValues(parameters.MaType, parameters.FastPeriod, parameters.Field, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate fast MA: %w", err)
	}

	slowMa, err := s.calcMaValues(parameters.MaType, parameters.SlowPeriod, parameters.Field, candlesticks)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate slow MA: %w", err)
	}

	// Both MAs valid from index slowPeriod-1. Crossover detection starts one bar after.
	startIdx := parameters.SlowPeriod

	signals := make([]models.Signal, 0)

	for i := startIdx; i < len(candlesticks); i++ {
		cross := detectCrossover(fastMa, slowMa, i)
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
