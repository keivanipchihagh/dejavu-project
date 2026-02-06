package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type OrderSide int

const (
	// OrderSideBuy represents an order to buy an asset.
	OrderSideBuy OrderSide = iota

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
