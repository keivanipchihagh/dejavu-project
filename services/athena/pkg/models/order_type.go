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

// MarshalJSON implements json.Marshaler interface
func (ot OrderType) MarshalJSON() ([]byte, error) {
	if !ot.IsValid() {
		return nil, fmt.Errorf("invalid OrderType: %d", int(ot))
	}
	return json.Marshal(ot.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (ot *OrderType) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "MARKET":
		*ot = OrderTypeMarket
	case "LIMIT":
		*ot = OrderTypeLimit
	case "STOP":
		*ot = OrderTypeStop
	case "STOP_LIMIT":
		*ot = OrderTypeStopLimit
	default:
		return fmt.Errorf("invalid OrderType string: %s", s)
	}
	return nil
}

// ParseOrderType converts a string to OrderType
func ParseOrderType(s string) (OrderType, error) {
	switch s {
	case "MARKET":
		return OrderTypeMarket, nil
	case "LIMIT":
		return OrderTypeLimit, nil
	case "STOP":
		return OrderTypeStop, nil
	case "STOP_LIMIT":
		return OrderTypeStopLimit, nil
	default:
		return OrderTypeMarket, fmt.Errorf("invalid OrderType string: %s", s)
	}
}

// ToInt converts OrderType to integer
func (ot OrderType) ToInt() int {
	return int(ot)
}
