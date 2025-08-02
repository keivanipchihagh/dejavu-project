package models

import (
	"fmt"
	"strings"
)

// OrderSide represents the side of an order (buy or sell)
type OrderSide int

const (
	// OrderSideBuy represents a buy order
	OrderSideBuy OrderSide = iota
	// OrderSideSell represents a sell order
	OrderSideSell
)

// String returns the string representation of OrderSide
func (os OrderSide) String() string {
	switch os {
	case OrderSideBuy:
		return "BUY"
	case OrderSideSell:
		return "SELL"
	default:
		return fmt.Sprintf("OrderSide(%d)", int(os))
	}
}

// IsValid checks if the OrderSide value is valid
func (os OrderSide) IsValid() bool {
	switch os {
	case OrderSideBuy, OrderSideSell:
		return true
	default:
		return false
	}
}

// ParseOrderSide converts a string to OrderSide
func ParseOrderSide(s string) (OrderSide, error) {
	var orderSideMap = map[string]OrderSide{
		"BUY":   OrderSideBuy,
		"SELL":  OrderSideSell,
		"LONG":  OrderSideBuy,
		"SHORT": OrderSideSell,
	}

	s = strings.ToUpper(s)
	os, ok := orderSideMap[s]
	if !ok {
		return OrderSideBuy, fmt.Errorf("invalid OrderSide string: %s", s)
	}
	return os, nil
}
