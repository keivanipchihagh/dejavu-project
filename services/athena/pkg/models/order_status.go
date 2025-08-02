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

// ParseOrderStatus converts a string to OrderStatus
func ParseOrderStatus(s string) (OrderStatus, error) {
	statuses := map[string]OrderStatus{
		"PENDING":          OrderStatusPending,
		"FILLED":           OrderStatusFilled,
		"CANCELLED":        OrderStatusCancelled,
		"PARTIALLY_FILLED": OrderStatusPartiallyFilled,
		"REJECTED":         OrderStatusRejected,
		"EXPIRED":          OrderStatusExpired,
	}

	os, ok := statuses[s]
	if !ok {
		return OrderStatusPending, fmt.Errorf("invalid OrderStatus string: %s", s)
	}
	return os, nil
}
