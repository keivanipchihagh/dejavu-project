package indicators

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// ===========================================================================
// Moving Average Convergence Divergence (MACD)
// ===========================================================================

type MACDParams struct {
	FastPeriod   int `json:"fast_period"`
	SlowPeriod   int `json:"slow_period"`
	SignalPeriod int `json:"signal_period"`
}

type MACD struct {
	indicator
	params MACDParams
}

func NewMACD(params MACDParams) (*MACD, error) {
	if params.FastPeriod <= 0 {
		return nil, fmt.Errorf("MACD fast period must be positive, got %d", params.FastPeriod)
	}
	if params.SlowPeriod <= 0 {
		return nil, fmt.Errorf("MACD slow period must be positive, got %d", params.SlowPeriod)
	}
	if params.SignalPeriod <= 0 {
		return nil, fmt.Errorf("MACD signal period must be positive, got %d", params.SignalPeriod)
	}
	if params.FastPeriod >= params.SlowPeriod {
		return nil, fmt.Errorf("MACD fast period (%d) must be less than slow period (%d)", params.FastPeriod, params.SlowPeriod)
	}

	macd := &MACD{
		indicator: indicator{
			Name:        "Moving Average Convergence Divergence",
			Acronym:     "MACD",
			Description: "The MACD is a trend-following momentum indicator that shows the relationship between two moving averages of an asset's price, consisting of the MACD line, signal line, and histogram.",
			Category:    "trend",
			Tags:        []string{"trend", "momentum", "moving average", "convergence", "divergence"},
		},
		params: params,
	}

	return macd, nil
}

func (i *MACD) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.SlowPeriod {
		return nil, fmt.Errorf("not enough values to calculate MACD: have %d, need %d", n, i.params.SlowPeriod)
	}

	// Calculate fast EMA
	fastEMA, err := NewEMA(EMAParams{Period: i.params.FastPeriod})
	if err != nil {
		return nil, fmt.Errorf("failed to create fast EMA: %v", err)
	}

	// Calculate slow EMA
	slowEMA, err := NewEMA(EMAParams{Period: i.params.SlowPeriod})
	if err != nil {
		return nil, fmt.Errorf("failed to create slow EMA: %v", err)
	}

	// Calculate EMAs
	fastEMAResult, err := fastEMA.Calculate(values)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate fast EMA: %v", err)
	}

	slowEMAResult, err := slowEMA.Calculate(values)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate slow EMA: %v", err)
	}

	// Calculate how many MACD values we can compute
	macdLength := len(slowEMAResult)
	if len(fastEMAResult) < macdLength {
		macdLength = len(fastEMAResult)
	}

	// Calculate MACD line (fast EMA - slow EMA)
	macdLine := make([]decimal.Decimal, macdLength)
	for j := 0; j < macdLength; j++ {
		fastIdx := len(fastEMAResult) - macdLength + j
		slowIdx := len(slowEMAResult) - macdLength + j
		macdLine[j] = fastEMAResult[fastIdx].Sub(slowEMAResult[slowIdx])
	}

	// Calculate signal line (EMA of MACD line)
	signalEMA, err := NewEMA(EMAParams{Period: i.params.SignalPeriod})
	if err != nil {
		return nil, fmt.Errorf("failed to create signal EMA: %v", err)
	}

	signalLine, err := signalEMA.Calculate(macdLine)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate signal line: %v", err)
	}

	// Calculate histogram (MACD line - signal line)
	histogramLength := len(signalLine)
	histogram := make([]decimal.Decimal, histogramLength)

	// Align MACD line with signal line
	macdStart := len(macdLine) - histogramLength

	for j := 0; j < histogramLength; j++ {
		macdIdx := macdStart + j
		histogram[j] = macdLine[macdIdx].Sub(signalLine[j])
	}

	// For simplicity, we'll return the MACD line
	// In a real implementation, you might want to return all three components
	// or create a struct to hold MACD line, signal line, and histogram
	return macdLine[macdStart:], nil
}
