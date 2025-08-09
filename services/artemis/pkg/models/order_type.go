package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// OrderType represents the mechanism by which an order will be executed.
// It determines when and how the order interacts with the market's order book.
//
// Common use cases:
// - Market orders: Immediate execution at best available price, guaranteed execution but not price
// - Limit orders: Set maximum (buy) or minimum (sell) acceptable price, may not execute immediately
// - Stop orders: Trigger at specified price, then execute as market order for risk management
// - Stop-limit orders: Combine stop trigger with limit price control
type OrderType int

// Supported OrderType values.
const (
	// OrderTypeMarket indicates the order will execute immediately at the
	// current best available price.
	OrderTypeMarket OrderType = iota

	// OrderTypeLimit indicates the order will execute at a specified price or
	// better. It may remain open until matched or cancelled.
	OrderTypeLimit

	// OrderTypeStop indicates the order will convert to a market order once
	// a specified stop price is reached.
	OrderTypeStop

	// OrderTypeStopLimit indicates the order will convert to a limit order
	// with a specified limit price once the stop price is reached.
	OrderTypeStopLimit
)

// IsMarket reports whether ot is OrderTypeMarket.
func (ot OrderType) IsMarket() bool {
	return ot == OrderTypeMarket
}

// IsLimit reports whether ot is OrderTypeLimit.
func (ot OrderType) IsLimit() bool {
	return ot == OrderTypeLimit
}

// IsStop reports whether ot is OrderTypeStop.
func (ot OrderType) IsStop() bool {
	return ot == OrderTypeStop
}

// IsStopLimit reports whether ot is OrderTypeStopLimit.
func (ot OrderType) IsStopLimit() bool {
	return ot == OrderTypeStopLimit
}

// String returns the human-readable name of the OrderType.
//
// It panics if ot is not one of the defined constants.
func (ot OrderType) String() string {
	switch ot {
	case OrderTypeMarket:
		return "Market"
	case OrderTypeLimit:
		return "Limit"
	case OrderTypeStop:
		return "Stop"
	case OrderTypeStopLimit:
		return "StopLimit"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidOrderType, int(ot)))
	}
}
