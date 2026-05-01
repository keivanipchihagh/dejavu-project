package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type OrderSide int

// Values start at 1 so the zero value (0) is reserved for "unspecified".
// This keeps the Go model in lockstep with the proto's OrderSide enum
// (where ORDER_SIDE_UNSPECIFIED = 0, ORDER_SIDE_BUY = 1, ORDER_SIDE_SELL = 2)
// — proto converters can do an identity cast instead of a +1 shift.
const (
	// OrderSideUnspecified is the zero value; never written deliberately.
	// Reading it back from storage means the row predates this convention.
	OrderSideUnspecified OrderSide = iota

	// OrderSideBuy represents an order to buy an asset.
	OrderSideBuy

	// OrderSideSell represents an order to sell an asset.
	OrderSideSell
)

// Opposite returns the opposite order side.
func (os OrderSide) Opposite() OrderSide {
	if os == OrderSideBuy {
		return OrderSideSell
	}
	return OrderSideBuy
}

func (os OrderSide) String() string {
	switch os {
	case OrderSideBuy:
		return "buy"
	case OrderSideSell:
		return "sell"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderSide, os))
	}
}

// IsBuy returns whether the order side is a buy order.
func (os OrderSide) IsBuy() bool {
	return os == OrderSideBuy
}

// IsSell returns whether the order side is a sell order.
func (os OrderSide) IsSell() bool {
	return os == OrderSideSell
}
