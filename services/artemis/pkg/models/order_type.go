package models

import (
	"errors"
	"fmt"
)

// OrderType represents the mechanism by which an order will be executed.
// It determines when and how the order interacts with the market’s order book.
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

var (
	// ErrInvalidOrderType is returned when formatting or inspecting an OrderType
	// that falls outside the defined constants.
	ErrInvalidOrderType = errors.New("invalid order type")

	// ErrUnknownOrderType is reserved for future use when mapping from external
	// representations (e.g., numeric codes or strings) to OrderType.
	ErrUnknownOrderType = errors.New("unknown order type value")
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
		panic(fmt.Sprintf("%w: %d", ErrInvalidOrderType, int(ot)))
	}
}
