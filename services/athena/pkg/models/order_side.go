package models

import (
	"encoding/json"
	"fmt"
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

// MarshalJSON implements json.Marshaler interface
func (os OrderSide) MarshalJSON() ([]byte, error) {
	if !os.IsValid() {
		return nil, fmt.Errorf("invalid OrderSide: %d", int(os))
	}
	return json.Marshal(os.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (os *OrderSide) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "BUY":
		*os = OrderSideBuy
	case "SELL":
		*os = OrderSideSell
	default:
		return fmt.Errorf("invalid OrderSide string: %s", s)
	}
	return nil
}

// ParseOrderSide converts a string to OrderSide
func ParseOrderSide(s string) (OrderSide, error) {
	switch s {
	case "BUY":
		return OrderSideBuy, nil
	case "SELL":
		return OrderSideSell, nil
	default:
		return OrderSideBuy, fmt.Errorf("invalid OrderSide string: %s", s)
	}
}

// ToInt converts OrderSide to integer
func (os OrderSide) ToInt() int {
	return int(os)
}
