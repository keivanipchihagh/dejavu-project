package indicators

import (
	"fmt"

	"github.com/shopspring/decimal"
)

// ===========================================================================
// Relative Strength Index (RSI)
// ===========================================================================

type RSIParams struct {
	Period int `json:"period"`
}

type RSI struct {
	indicator
	params RSIParams
}

func NewRSI(params RSIParams) (*RSI, error) {
	if params.Period <= 0 {
		return nil, fmt.Errorf("RSI period must be positive, got %d", params.Period)
	}

	rsi := &RSI{
		indicator: indicator{
			Name:        "Relative Strength Index",
			Acronym:     "RSI",
			Description: "The RSI is a momentum oscillator that measures the speed and magnitude of recent price changes to evaluate overbought or oversold conditions.",
			Category:    "momentum",
			Tags:        []string{"momentum", "oscillator", "overbought", "oversold"},
		},
		params: params,
	}

	return rsi, nil
}

func (i *RSI) Calculate(values []decimal.Decimal) ([]decimal.Decimal, error) {
	n := len(values)
	if n < i.params.Period+1 {
		return nil, fmt.Errorf("not enough values to calculate RSI: have %d, need %d", n, i.params.Period+1)
	}

	// Calculate price changes
	changes := make([]decimal.Decimal, n-1)
	for j := 1; j < n; j++ {
		changes[j-1] = values[j].Sub(values[j-1])
	}

	// Separate gains and losses
	gains := make([]decimal.Decimal, len(changes))
	losses := make([]decimal.Decimal, len(changes))
	for j, change := range changes {
		if change.GreaterThan(decimal.Zero) {
			gains[j] = change
		} else {
			losses[j] = change.Abs()
		}
	}

	// Calculate initial average gain and loss
	var avgGain, avgLoss decimal.Decimal
	for j := 0; j < i.params.Period; j++ {
		avgGain = avgGain.Add(gains[j])
		avgLoss = avgLoss.Add(losses[j])
	}
	avgGain = avgGain.Div(decimal.NewFromInt(int64(i.params.Period)))
	avgLoss = avgLoss.Div(decimal.NewFromInt(int64(i.params.Period)))

	// Calculate RSI values
	rsi := make([]decimal.Decimal, n-i.params.Period)

	// First RSI value
	if avgLoss.Equal(decimal.Zero) {
		rsi[0] = decimal.NewFromInt(100)
	} else {
		rs := avgGain.Div(avgLoss)
		rsi[0] = decimal.NewFromInt(100).Sub(decimal.NewFromInt(100).Div(decimal.NewFromInt(1).Add(rs)))
	}

	// Calculate subsequent RSI values using smoothing
	for j := i.params.Period; j < n-1; j++ {
		idx := j - i.params.Period

		// Update average gain and loss using smoothing
		avgGain = avgGain.Mul(decimal.NewFromInt(int64(i.params.Period - 1))).Add(gains[j]).Div(decimal.NewFromInt(int64(i.params.Period)))
		avgLoss = avgLoss.Mul(decimal.NewFromInt(int64(i.params.Period - 1))).Add(losses[j]).Div(decimal.NewFromInt(int64(i.params.Period)))

		if avgLoss.Equal(decimal.Zero) {
			rsi[idx+1] = decimal.NewFromInt(100)
		} else {
			rs := avgGain.Div(avgLoss)
			rsi[idx+1] = decimal.NewFromInt(100).Sub(decimal.NewFromInt(100).Div(decimal.NewFromInt(1).Add(rs)))
		}
	}

	return rsi, nil
}
