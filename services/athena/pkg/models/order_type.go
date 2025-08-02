package models

import (
	"encoding/json"
	"fmt"
)

// OrderType represents the type of an order
type OrderType int

const (
	// OrderTypeMarket represents a market order
	OrderTypeMarket OrderType = iota
	// OrderTypeLimit represents a limit order
	OrderTypeLimit
	// OrderTypeStop represents a stop order
	OrderTypeStop
	// OrderTypeStopLimit represents a stop-limit order
	OrderTypeStopLimit
)

// String returns the string representation of OrderType
func (ot OrderType) String() string {
	switch ot {
	case OrderTypeMarket:
		return "MARKET"
	case OrderTypeLimit:
		return "LIMIT"
	case OrderTypeStop:
		return "STOP"
	case OrderTypeStopLimit:
		return "STOP_LIMIT"
	default:
		return fmt.Sprintf("OrderType(%d)", int(ot))
	}
}

// IsValid checks if the OrderSide value is valid
func (ot OrderType) IsValid() bool {
	switch ot {
	case OrderTypeMarket,
		OrderTypeLimit,
		OrderTypeStop,
		OrderTypeStopLimit:
		return true
	default:
		return false
	}
}

// ParseOrderType converts a string to OrderType
func ParseOrderType(s string) (OrderType, error) {
	orderTypes := map[string]OrderType{
		"MARKET":     OrderTypeMarket,
		"LIMIT":      OrderTypeLimit,
		"STOP":       OrderTypeStop,
		"STOP_LIMIT": OrderTypeStopLimit,
	}

	ot, ok := orderTypes[s]
	if !ok {
		return OrderTypeMarket, fmt.Errorf("invalid OrderType string: %s", s)
	}
	return ot, nil
}
