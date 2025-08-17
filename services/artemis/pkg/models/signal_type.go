package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// SignalType represents the recommended trading action for a given signal.
// It indicates whether to buy or sell.
type SignalType int

// Supported SignalType values.
const (
	// SignalTypeBuy indicates a buy signal: enter or increase a long position.
	SignalTypeBuy SignalType = iota

	// SignalTypeSell indicates a sell signal: exit or reduce a long position,
	// or enter/increase a short position.
	SignalTypeSell
)

// IsBuy reports whether st is a buy signal.
func (st SignalType) IsBuy() bool {
	return st == SignalTypeBuy
}

// IsSell reports whether st is a sell signal.
func (st SignalType) IsSell() bool {
	return st == SignalTypeSell
}

// String returns the human-readable name of the SignalType.
// It panics if st is not one of the defined constants.
func (st SignalType) String() string {
	switch st {
	case SignalTypeBuy:
		return "Buy"
	case SignalTypeSell:
		return "Sell"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidSignalType, int(st)))
	}
}
