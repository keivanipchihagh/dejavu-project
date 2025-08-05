package models

type OrderStatus int // OrderStatus represents the status of an order

// Order Status
const (
	OrderStatusPending         OrderStatus = iota // OrderStatusPending represents a pending order
	OrderStatusFilled                             // OrderStatusFilled represents a filled order
	OrderStatusCancelled                          // OrderStatusCancelled represents a cancelled order
	OrderStatusPartiallyFilled                    // OrderStatusPartiallyFilled represents a partially filled order
	OrderStatusRejected                           // OrderStatusRejected represents a rejected order
	OrderStatusExpired                            // OrderStatusExpired represents an expired order
)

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
		return "Unknown"
	}
}
