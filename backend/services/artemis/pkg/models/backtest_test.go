package models

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBacktestParameters_Validate_Valid(t *testing.T) {
	cases := []BacktestParameters{
		{Capital: 10_000, CommissionPtc: 0.001, Slippage: 0.0005, RiskPerTrade: 1},
		{Capital: 1, CommissionPtc: 0, Slippage: 0, RiskPerTrade: 0.0001},
		{Capital: 1e9, CommissionPtc: 0.999, Slippage: 0.999, RiskPerTrade: 1},
	}
	for i, p := range cases {
		assert.NoErrorf(t, p.Validate(), "case %d: %+v", i, p)
	}
}

func TestBacktestParameters_Validate_BadCapital(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		err := BacktestParameters{Capital: v, RiskPerTrade: 0.5}.Validate()
		assert.Truef(t, errors.Is(err, ErrBacktestInvalidCapital), "expected capital error for v=%v, got %v", v, err)
	}
}

func TestBacktestParameters_Validate_BadCommission(t *testing.T) {
	// Commission must be in [0, 1). 1.0 and above mean the broker takes the
	// whole trade — nonsense and breaks the engine's qty math.
	for _, v := range []float64{-0.01, 1.0, 1.5, math.NaN(), math.Inf(1)} {
		err := BacktestParameters{Capital: 10000, CommissionPtc: v, RiskPerTrade: 0.5}.Validate()
		assert.Truef(t, errors.Is(err, ErrBacktestInvalidCommission), "expected commission error for v=%v, got %v", v, err)
	}
}

func TestBacktestParameters_Validate_BadSlippage(t *testing.T) {
	for _, v := range []float64{-0.01, 1.0, 1.5, math.NaN(), math.Inf(1)} {
		err := BacktestParameters{Capital: 10000, Slippage: v, RiskPerTrade: 0.5}.Validate()
		assert.Truef(t, errors.Is(err, ErrBacktestInvalidSlippage), "expected slippage error for v=%v, got %v", v, err)
	}
}

func TestBacktestParameters_Validate_BadRiskPerTrade(t *testing.T) {
	// Risk must be (0, 1]. 0 is "deploy nothing" → engine can't size.
	// > 1 is margin we don't model.
	for _, v := range []float64{0, -0.01, 1.01, math.NaN(), math.Inf(1)} {
		err := BacktestParameters{Capital: 10000, RiskPerTrade: v}.Validate()
		assert.Truef(t, errors.Is(err, ErrBacktestInvalidRiskPerTrade), "expected risk error for v=%v, got %v", v, err)
	}
}
