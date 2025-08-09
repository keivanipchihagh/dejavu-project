package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// OrderStatus represents the current state of a trading order.
// It tracks the order's lifecycle from creation through execution, cancellation,
// rejection, or expiration.
//
// Order Lifecycle:
// 1. Pending: Initial state after order submission
// 2. Transitions:
//    - Success path: Pending -> PartiallyFilled -> Filled
//    - Cancel path: Pending/PartiallyFilled -> Cancelled
//    - Failure paths:
//      * Pending -> Rejected (validation/broker refusal)
//      * Pending/PartiallyFilled -> Expired (time limit reached)
type OrderStatus int

// Valid OrderStatus values.
const (
	// OrderStatusPending indicates the order has been received by the system
	// and is awaiting matching or execution.
	//
	// A pending order remains active until it is either (partially) filled,
	// cancelled, rejected, or expires.
	OrderStatusPending OrderStatus = iota

	// OrderStatusFilled indicates the order has been completely executed
	// at the desired price(s) and quantity.
	//
	// This is a terminal state: no further transitions occur.
	OrderStatusFilled

	// OrderStatusCancelled indicates the order was explicitly cancelled
	// by the user or the system before it could be fully executed.
	//
	// Cancellation is a terminal state.
	OrderStatusCancelled

	// OrderStatusPartiallyFilled indicates that some, but not all, of the
	// order's quantity has been executed.
	//
	// A partially filled order remains active; it may fill again,
	// be cancelled, or expire.
	OrderStatusPartiallyFilled

	// OrderStatusRejected indicates the order failed validation or was
	// refused by the exchange/broker.
	//
	// Rejection is a terminal state.
	OrderStatusRejected

	// OrderStatusExpired indicates the order reached its time-in-force limit
	// (e.g., GTC, IOC, FOK) without full execution and was removed.
	//
	// Expiration is a terminal state.
	OrderStatusExpired
)

// IsPending reports whether os is OrderStatusPending.
func (os OrderStatus) IsPending() bool {
	return os == OrderStatusPending
}

// IsFilled reports whether os is OrderStatusFilled.
func (os OrderStatus) IsFilled() bool {
	return os == OrderStatusFilled
}

// IsCancelled reports whether os is OrderStatusCancelled.
func (os OrderStatus) IsCancelled() bool {
	return os == OrderStatusCancelled
}

// IsPartiallyFilled reports whether os is OrderStatusPartiallyFilled.
func (os OrderStatus) IsPartiallyFilled() bool {
	return os == OrderStatusPartiallyFilled
}

// IsRejected reports whether os is OrderStatusRejected.
func (os OrderStatus) IsRejected() bool {
	return os == OrderStatusRejected
}

// IsExpired reports whether os is OrderStatusExpired.
func (os OrderStatus) IsExpired() bool {
	return os == OrderStatusExpired
}

// IsActive reports whether the order is still active (open for further execution).
//
// Active statuses are Pending or PartiallyFilled.
func (os OrderStatus) IsActive() bool {
	return os.IsPending() || os.IsPartiallyFilled()
}

// IsFinal reports whether the order is in a terminal state: it can no longer
// transition to any other status.
//
// Final statuses are Filled, Cancelled, Rejected, or Expired.
func (os OrderStatus) IsFinal() bool {
	return os.IsFilled() || os.IsCancelled() || os.IsRejected() || os.IsExpired()
}

// IsExecuted reports whether the order has had any execution against it.
//
// Executed statuses include Filled or PartiallyFilled.
func (os OrderStatus) IsExecuted() bool {
	return os == OrderStatusFilled || os == OrderStatusPartiallyFilled
}

// String returns the human-readable name of the OrderStatus.
//
// It panics if os is not one of the defined constants.
func (os OrderStatus) String() string {
	switch os {
	case OrderStatusPending:
		return "Pending"
	case OrderStatusFilled:
		return "Filled"
	case OrderStatusCancelled:
		return "Cancelled"
	case OrderStatusPartiallyFilled:
		return "PartiallyFilled"
	case OrderStatusRejected:
		return "Rejected"
	case OrderStatusExpired:
		return "Expired"
	default:
		// Defensive: catch any out-of-range values during development.
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidOrderStatus, int(os)))
	}
}
