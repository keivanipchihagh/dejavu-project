package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// SignalType represents the recommended trading action for a given signal.
// It indicates whether to buy, sell, or hold (no action).
//
// Signal Types and Usage:
// 1. Buy Signals:
//    - Enter new long positions
//    - Add to existing long positions
//    - Exit/reduce short positions
//
// 2. Sell Signals:
//    - Enter new short positions
//    - Add to existing short positions
//    - Exit/reduce long positions
//
// 3. Hold Signals:
//    - Maintain current positions
//    - No new positions recommended
//    - Used when market conditions are unclear
type SignalType int

// Supported SignalType values.
const (
	// SignalTypeBuy indicates a buy signal: enter or increase a long position.
	SignalTypeBuy SignalType = iota

	// SignalTypeSell indicates a sell signal: exit or reduce a long position,
	// or enter/increase a short position.
	SignalTypeSell

	// SignalTypeHold indicates a hold signal: maintain current positions,
	// no trading action required.
	SignalTypeHold
)

// IsActionable reports whether st requires trading action.
// It returns true for Buy or Sell, false for Hold.
func (st SignalType) IsActionable() bool {
	return st != SignalTypeHold
}

// IsBuy reports whether st is a buy signal.
func (st SignalType) IsBuy() bool {
	return st == SignalTypeBuy
}

// IsSell reports whether st is a sell signal.
func (st SignalType) IsSell() bool {
	return st == SignalTypeSell
}

// IsHold reports whether st is a hold signal.
func (st SignalType) IsHold() bool {
	return st == SignalTypeHold
}

// String returns the human-readable name of the SignalType.
// It panics if st is not one of the defined constants.
func (st SignalType) String() string {
	switch st {
	case SignalTypeBuy:
		return "Buy"
	case SignalTypeSell:
		return "Sell"
	case SignalTypeHold:
		return "Hold"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidSignalType, int(st)))
	}
}
