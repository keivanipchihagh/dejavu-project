package models

import (
	"errors"
	"fmt"
)

// PositionSide represents the direction of a trading position.
// It indicates whether the position benefits from price increases (long)
// or price decreases (short).
type PositionSide int

const (
	// PositionSideLong indicates a long position, which profits from price rises.
	PositionSideLong PositionSide = iota

	// PositionSideShort indicates a short position, which profits from price falls.
	PositionSideShort
)

var (
	ErrInvalidPositionSide = errors.New("invalid position side")
	ErrUnknownPositionSide = errors.New("unknown position side value")
)

// IsLong reports whether ps is PositionSideLong.
func (ps PositionSide) IsLong() bool {
	return ps == PositionSideLong
}

// IsShort reports whether ps is PositionSideShort.
func (ps PositionSide) IsShort() bool {
	return ps == PositionSideShort
}

// GetOpposite returns the inverse position side: Long ↔ Short.
// It panics if ps is not a valid PositionSide.
func (ps PositionSide) GetOpposite() PositionSide {
	switch ps {
	case PositionSideLong:
		return PositionSideShort
	case PositionSideShort:
		return PositionSideLong
	default:
		panic(fmt.Sprintf("%w: %d", ErrUnknownPositionSide, int(ps)))
	}
}

// GetOrderSide maps the position side to an OrderSide:
// Long → Buy, Short → Sell.
// It panics if ps is not a valid PositionSide.
func (ps PositionSide) GetOrderSide() OrderSide {
	switch ps {
	case PositionSideLong:
		return OrderSideBuy
	case PositionSideShort:
		return OrderSideSell
	default:
		panic(fmt.Sprintf("%w: %d", ErrUnknownPositionSide, int(ps)))
	}
}

// String returns the human-readable name of the PositionSide.
// It panics if ps is not one of the defined constants.
func (ps PositionSide) String() string {
	switch ps {
	case PositionSideLong:
		return "Long"
	case PositionSideShort:
		return "Short"
	default:
		panic(fmt.Sprintf("%w: %d", ErrInvalidPositionSide, int(ps)))
	}
}
