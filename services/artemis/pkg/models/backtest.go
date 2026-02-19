package models

import (
	"time"

	"github.com/google/uuid"
)

type BacktestParameters struct {
	CommissionPtc float64 `json:"commission_ptc"`
	Capital       float64 `json:"capital"`
}

type Backtest struct {
	Id           uuid.UUID          `json:"id"`
	Parameters   BacktestParameters `json:"backtest_parameters"`
	Signals      []Signal           `json:"signals"`
	Orders       []Order            `json:"orders"`
	Candlesticks []CandleStick      `json:"candlesticks"`
	Strategy     Strategy           `json:"strategy"`
	Cash         float64            `json:"cash"`
	CreatedAt    time.Time          `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration
func NewBacktest(backtestParameters BacktestParameters) *Backtest {
	return &Backtest{
		Id:           uuid.New(),
		Signals:      make([]Signal, 0),
		Candlesticks: make([]CandleStick, 0),
		Strategy:     Strategy{},
		Parameters:   backtestParameters,
		CreatedAt:    time.Now().UTC(),
	}
}
