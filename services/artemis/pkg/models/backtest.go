package models

import (
	"time"

	"github.com/google/uuid"
)

type BacktestConfigs struct {
	// InitialCapital is the starting capital amount for the backtest.
	// Represents the total funds available at the beginning of the simulation.
	// All sizing and performance calculations are based on this amount.
	InitialCapital float64 `json:"initial_capital"`

	// CommissionPtc is the transaction cost charged per trade as a percentage,
	// expressed as a decimal. Applied to both buy and sell trades to simulate
	// realistic trading costs.
	// Example: A value of 0.001 represents a 0.1% commission per trade.
	CommissionPtc float64 `json:"commission"`
}

type Backtest struct {
	Id           uuid.UUID        `json:"id"`
	Configs      *BacktestConfigs `json:"configs"`
	Signals      []Signal         `json:"signals"`
	Candlesticks []*CandleStick   `json:"candlesticks"`

	Cash float64 `json:"cash"`

	CurrentPrice float64   `json:"current_price"`
	CurrentTime  time.Time `json:"current_time"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration
func NewBacktest(configs *BacktestConfigs) *Backtest {
	return &Backtest{
		Id:           uuid.New(),
		Configs:      configs,
		Signals:      make([]Signal, 0),
		Candlesticks: make([]*CandleStick, 0),
		Cash:         configs.InitialCapital,
		CurrentPrice: 0.0,
		CurrentTime:  time.Now().UTC(),
		CreatedAt:    time.Now().UTC(),
	}
}
