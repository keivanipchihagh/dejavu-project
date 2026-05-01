package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type OrderStatus int

// Values start at 1 so the zero value (0) is reserved for "unspecified".
// Mirrors the proto OrderStatus enum.
const (
	// OrderStatusUnspecified is the zero value; never written deliberately.
	OrderStatusUnspecified OrderStatus = iota

	// OrderStatusPending indicates the order has been received by the system
	// and is awaiting matching or execution.
	OrderStatusPending

	// OrderStatusFilled indicates the order has been completely executed
	// at the desired price(s) and quantity.
	OrderStatusFilled

	// OrderStatusCancelled indicates the order was explicitly cancelled
	// by the user or the system before it could be fully executed.
	OrderStatusCancelled

	// OrderStatusRejected indicates the order failed validation or was
	// refused by the exchange/broker.
	OrderStatusRejected
)

// IsPending returns whether the order status is pending.
func (o OrderStatus) IsPending() bool {
	return o == OrderStatusPending
}

// IsFilled returns whether the order status is filled.
func (o OrderStatus) IsFilled() bool {
	return o == OrderStatusFilled
}

// IsCancelled returns whether the order status is cancelled.
func (o OrderStatus) IsCancelled() bool {
	return o == OrderStatusCancelled
}

// IsRejected returns whether the order status is rejected.
func (o OrderStatus) IsRejected() bool {
	return o == OrderStatusRejected
}

func (o OrderStatus) String() string {
	switch o {
	case OrderStatusPending:
		return "pending"
	case OrderStatusFilled:
		return "filled"
	case OrderStatusCancelled:
		return "cancelled"
	case OrderStatusRejected:
		return "rejected"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderStatus, o))
	}
}
