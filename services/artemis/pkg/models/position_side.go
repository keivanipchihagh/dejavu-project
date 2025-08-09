package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// PositionSide represents the direction of a trading position.
// It indicates whether the position benefits from price increases (long)
// or price decreases (short).
//
// Position Mechanics:
// - Long positions:
//   * Profit when price rises
//   * Loss when price falls
//   * Entry: Buy to open, Sell to close
//   * Maximum loss: Initial investment
//   * Maximum gain: Unlimited
//
// - Short positions:
//   * Profit when price falls
//   * Loss when price rises
//   * Entry: Sell to open, Buy to close
//   * Maximum loss: Unlimited
//   * Maximum gain: Price falling to zero
type PositionSide int

const (
	// PositionSideLong indicates a long position, which profits from price rises.
	PositionSideLong PositionSide = iota

	// PositionSideShort indicates a short position, which profits from price falls.
	PositionSideShort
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
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownPositionSide, int(ps)))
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
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownPositionSide, int(ps)))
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
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidPositionSide, int(ps)))
	}
}
