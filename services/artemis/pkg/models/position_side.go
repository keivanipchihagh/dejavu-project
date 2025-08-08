package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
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

// IsLong reports whether ps is PositionSideLong.
func (ps PositionSide) IsLong() bool {
	return ps == PositionSideLong
}

// IsShort reports whether ps is PositionSideShort.
func (ps PositionSide) IsShort() bool {
	return ps == PositionSideShort
}

// GetOpposite returns the inverse position side: Long ↔ Short.
// It returns an error if ps is not a valid PositionSide.
func (ps PositionSide) GetOpposite() (PositionSide, error) {
	switch ps {
	case PositionSideLong:
		return PositionSideShort, nil
	case PositionSideShort:
		return PositionSideLong, nil
	default:
		return 0, fmt.Errorf("%w: %d", pkg.ErrUnknownPositionSide, int(ps))
	}
}

// GetOrderSide maps the position side to an OrderSide:
// Long → Buy, Short → Sell.
// It returns an error if ps is not a valid PositionSide.
func (ps PositionSide) GetOrderSide() (OrderSide, error) {
	switch ps {
	case PositionSideLong:
		return OrderSideBuy, nil
	case PositionSideShort:
		return OrderSideSell, nil
	default:
		return 0, fmt.Errorf("%w: %d", pkg.ErrUnknownPositionSide, int(ps))
	}
}

// String returns the human-readable name of the PositionSide.
// It returns an error string if ps is not one of the defined constants.
func (ps PositionSide) String() string {
	switch ps {
	case PositionSideLong:
		return "Long"
	case PositionSideShort:
		return "Short"
	default:
		return fmt.Sprintf("UnknownPositionSide(%d)", int(ps))
	}
}
