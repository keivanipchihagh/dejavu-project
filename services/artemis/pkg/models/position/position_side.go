package position

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models/order"
)

type PositionSide int

const (
	// PositionSideLong indicates a long position, which profits from price rises.
	PositionSideLong PositionSide = iota

	// PositionSideShort indicates a short position, which profits from price falls.
	PositionSideShort
)

// Opposite returns the opposite position side.
func (p PositionSide) Opposite() PositionSide {
	if p == PositionSideLong {
		return PositionSideShort
	}
	return PositionSideLong
}

// IsLong returns true if the position side is long.
func (p PositionSide) IsLong() bool {
	return p == PositionSideLong
}

// IsShort returns true if the position side is short.
func (p PositionSide) IsShort() bool {
	return p == PositionSideShort
}

// OppositeOrderSide returns the opposite order side.
func (p PositionSide) OppositeOrderSide() order.OrderSide {
	if p == PositionSideLong {
		return order.OrderSideSell
	}
	return order.OrderSideBuy
}

func (p PositionSide) String() string {
	switch p {
	case PositionSideLong:
		return "long"
	case PositionSideShort:
		return "short"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownPositionSide, p))
	}
}
