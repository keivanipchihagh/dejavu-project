package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// OrderSide represents the direction of a trading order.
// It indicates whether the order is intended to buy or sell an asset.
//
// In traditional trading:
// - Buy orders are used to enter long positions or exit short positions
// - Sell orders are used to enter short positions or exit long positions
type OrderSide int

// Supported OrderSide values.
const (
	// OrderSideBuy indicates the order will purchase the underlying asset.
	// This typically opens or increases a long position.
	OrderSideBuy OrderSide = iota

	// OrderSideSell indicates the order will sell the underlying asset.
	// This typically opens or increases a short position, or closes a long.
	OrderSideSell
)

// IsBuy reports whether os is OrderSideBuy.
func (os OrderSide) IsBuy() bool {
	return os == OrderSideBuy
}

// IsSell reports whether os is OrderSideSell.
func (os OrderSide) IsSell() bool {
	return os == OrderSideSell
}

// GetOpposite returns the inverse side of the order:
// Buy ↔ Sell.
//
// It panics if os is not a valid OrderSide.
func (os OrderSide) GetOpposite() OrderSide {
	switch os {
	case OrderSideBuy:
		return OrderSideSell
	case OrderSideSell:
		return OrderSideBuy
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderSide, int(os)))
	}
}

// GetPositionSide maps the order side to a PositionSide value.
// A buy order corresponds to a long position; a sell order corresponds
// to a short position.
//
// It panics if os is not a valid OrderSide.
func (os OrderSide) GetPositionSide() PositionSide {
	switch os {
	case OrderSideBuy:
		return PositionSideLong
	case OrderSideSell:
		return PositionSideShort
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderSide, int(os)))
	}
}

// String returns the human-readable name of the OrderSide.
//
// It panics if os is not one of the defined constants.
func (os OrderSide) String() string {
	switch os {
	case OrderSideBuy:
		return "Buy"
	case OrderSideSell:
		return "Sell"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidOrderSide, int(os)))
	}
}
