package models

import (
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

// IsPending returns true if the order status is pending
func (os OrderStatus) IsPending() bool {
	return os == OrderStatusPending
}

// IsFilled returns true if the order status is filled
func (os OrderStatus) IsFilled() bool {
	return os == OrderStatusFilled
}

// IsCancelled returns true if the order status is cancelled
func (os OrderStatus) IsCancelled() bool {
	return os == OrderStatusCancelled
}

// IsPartiallyFilled returns true if the order status is partially filled
func (os OrderStatus) IsPartiallyFilled() bool {
	return os == OrderStatusPartiallyFilled
}

// IsRejected returns true if the order status is rejected
func (os OrderStatus) IsRejected() bool {
	return os == OrderStatusRejected
}

// IsExpired returns true if the order status is expired
func (os OrderStatus) IsExpired() bool {
	return os == OrderStatusExpired
}

// IsActive returns true if the order is still active (pending or partially filled)
func (os OrderStatus) IsActive() bool {
	return os == OrderStatusPending || os == OrderStatusPartiallyFilled
}

// IsFinal returns true if the order status is final (filled, cancelled, rejected, expired)
func (os OrderStatus) IsFinal() bool {
	return os == OrderStatusFilled || os == OrderStatusCancelled || os == OrderStatusRejected || os == OrderStatusExpired
}

// IsExecuted returns true if the order has been executed (filled or partially filled)
func (os OrderStatus) IsExecuted() bool {
	return os == OrderStatusFilled || os == OrderStatusPartiallyFilled
}
