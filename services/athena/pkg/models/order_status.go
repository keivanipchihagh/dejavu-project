package models

import (
	"encoding/json"
	"fmt"
)

// OrderStatus represents the status of an order
type OrderStatus int

const (
	// OrderStatusPending represents a pending order
	OrderStatusPending OrderStatus = iota
	// OrderStatusFilled represents a filled order
	OrderStatusFilled
	// OrderStatusCancelled represents a cancelled order
	OrderStatusCancelled
	// OrderStatusPartiallyFilled represents a partially filled order
	OrderStatusPartiallyFilled
	// OrderStatusRejected represents a rejected order
	OrderStatusRejected
	// OrderStatusExpired represents an expired order
	OrderStatusExpired
)

// String returns the string representation of OrderStatus
func (os OrderStatus) String() string {
	switch os {
	case OrderStatusPending:
		return "PENDING"
	case OrderStatusFilled:
		return "FILLED"
	case OrderStatusCancelled:
		return "CANCELLED"
	case OrderStatusPartiallyFilled:
		return "PARTIALLY_FILLED"
	case OrderStatusRejected:
		return "REJECTED"
	case OrderStatusExpired:
		return "EXPIRED"
	default:
		return fmt.Sprintf("OrderStatus(%d)", int(os))
	}
}

// IsValid checks if the OrderSide value is valid
func (os OrderStatus) IsValid() bool {
	switch os {
	case OrderStatusPending,
		OrderStatusFilled,
		OrderStatusCancelled,
		OrderStatusPartiallyFilled,
		OrderStatusRejected,
		OrderStatusExpired:
		return true
	default:
		return false
	}
}

// MarshalJSON implements json.Marshaler interface
func (os OrderStatus) MarshalJSON() ([]byte, error) {
	if !os.IsValid() {
		return nil, fmt.Errorf("invalid OrderStatus: %d", int(os))
	}
	return json.Marshal(os.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (os *OrderStatus) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "PENDING":
		*os = OrderStatusPending
	case "FILLED":
		*os = OrderStatusFilled
	case "CANCELLED":
		*os = OrderStatusCancelled
	case "PARTIALLY_FILLED":
		*os = OrderStatusPartiallyFilled
	case "REJECTED":
		*os = OrderStatusRejected
	case "EXPIRED":
		*os = OrderStatusExpired
	default:
		return fmt.Errorf("invalid OrderStatus string: %s", s)
	}
	return nil
}

// ParseOrderStatus converts a string to OrderStatus
func ParseOrderStatus(s string) (OrderStatus, error) {
	switch s {
	case "PENDING":
		return OrderStatusPending, nil
	case "FILLED":
		return OrderStatusFilled, nil
	case "CANCELLED":
		return OrderStatusCancelled, nil
	case "PARTIALLY_FILLED":
		return OrderStatusPartiallyFilled, nil
	case "REJECTED":
		return OrderStatusRejected, nil
	case "EXPIRED":
		return OrderStatusExpired, nil
	default:
		return OrderStatusPending, fmt.Errorf("invalid OrderStatus string: %s", s)
	}
}

// ToInt converts OrderStatus to integer
func (os OrderStatus) ToInt() int {
	return int(os)
}
