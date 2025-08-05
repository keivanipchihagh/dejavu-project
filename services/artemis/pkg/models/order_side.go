package models

import (
	"errors"
	"fmt"
)

// OrderSide represents the direction of a trading order.
// It indicates whether the order is intended to open or close
// a long (buy) or short (sell) position.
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

var (
	ErrInvalidOrderSide = errors.New("invalid order side")
	ErrUnknownOrderSide = errors.New("unknown order side value")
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
		panic(fmt.Sprintf("%w: %d", ErrUnknownOrderSide, int(os)))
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
		panic(fmt.Sprintf("%w: %d", ErrUnknownOrderSide, int(os)))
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
		panic(fmt.Sprintf("%w: %d", ErrInvalidOrderSide, int(os)))
	}
}
