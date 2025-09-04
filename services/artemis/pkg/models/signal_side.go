package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// SignalSide represents the recommended trading action for a given signal.
// It indicates whether to buy or sell.
type SignalSide int

// Supported SignalSide values.
const (
	// SignalSideBuy indicates a buy signal: enter or increase a long position.
	SignalSideBuy SignalSide = iota

	// SignalSideSell indicates a sell signal: exit or reduce a long position,
	// or enter/increase a short position.
	SignalSideSell
)

// IsBuy reports whether st is a buy signal.
func (st SignalSide) IsBuy() bool {
	return st == SignalSideBuy
}

// IsSell reports whether st is a sell signal.
func (st SignalSide) IsSell() bool {
	return st == SignalSideSell
}

// String returns the human-readable name of the SignalSide.
// It panics if st is not one of the defined constants.
func (st SignalSide) String() string {
	switch st {
	case SignalSideBuy:
		return "Buy"
	case SignalSideSell:
		return "Sell"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidSignalSide, int(st)))
	}
}
