package models

import (
	"time"

	"github.com/google/uuid"
)

type Backtest struct {
	Id            uuid.UUID     `json:"id"`
	CommissionPtc float64       `json:"commission_ptc"`
	Signals       []Signal      `json:"signals"`
	Orders        []Order       `json:"orders"`
	Candlesticks  []CandleStick `json:"candlesticks"`
	Strategy      Strategy      `json:"strategy"`
	Capital       float64       `json:"capital"`
	CreatedAt     time.Time     `json:"created_at"`
}

// NewBacktest creates a new Backtest instance with the given configuration
func NewBacktest(capital float64, commissionPtc float64) *Backtest {
	return &Backtest{
		Id:            uuid.New(),
		Signals:       make([]Signal, 0),
		Candlesticks:  make([]CandleStick, 0),
		Strategy:      Strategy{},
		Capital:       capital,
		CommissionPtc: commissionPtc,
		CreatedAt:     time.Now().UTC(),
	}
}
