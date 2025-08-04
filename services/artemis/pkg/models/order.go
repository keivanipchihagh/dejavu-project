package models

import (
	"errors"
	"fmt"
	"time"
)

type (
	OrderType   int // OrderType represents the type of an order
	OrderSide   int // OrderSide represents the side of an order (buy or sell)
	OrderStatus int // OrderStatus represents the status of an order
)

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

const (
	// OrderSideBuy represents a buy order
	OrderSideBuy OrderSide = iota
	// OrderSideSell represents a sell order
	OrderSideSell
)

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

// Order represents a trading order with all its associated details and metadata.
// This struct is used for creating, tracking, and managing trading orders across
// different markets and trading strategies.
type Order struct {
	// ID is the unique identifier for the order.
	// This field is required and must be a non-empty string.
	ID string `json:"id" validate:"required"`

	// Side indicates whether this is a buy or sell order.
	// This field is required and must be a valid OrderSide value.
	Side OrderSide `json:"side" validate:"required"`

	// Type specifies the order type (e.g., market, limit, stop, stop-limit).
	// This field is required and must be a valid OrderType value.
	Type OrderType `json:"type" validate:"required"`

	// Status represents the current state of the order (e.g., pending, filled, cancelled).
	// This field is required and must be a valid OrderStatus value.
	Status OrderStatus `json:"status" validate:"required"`

	// Quantity is the total amount to buy or sell.
	// This field is required and must be greater than 0.
	Quantity float64 `json:"quantity" validate:"required,gt=0"`

	// Price is the limit price for limit orders or the execution price for market orders.
	// For market orders, this may be 0 initially and filled after execution.
	// Must be greater than or equal to 0.
	Price float64 `json:"price" validate:"gte=0"`

	// StopPrice is the trigger price for stop orders and stop-limit orders.
	// This field is optional (omitted from JSON if zero) and only relevant for stop orders.
	// Must be greater than or equal to 0 when specified.
	StopPrice float64 `json:"stop_price,omitempty" validate:"gte=0"`

	// FilledQuantity is the amount of the order that has been executed.
	// For partially filled orders, this will be less than Quantity.
	// Must be greater than or equal to 0 and less than or equal to Quantity.
	FilledQuantity float64 `json:"filled_quantity" validate:"gte=0"`

	// RemainingQuantity is the amount of the order that has not yet been executed.
	// This should equal Quantity - FilledQuantity.
	// Must be greater than or equal to 0.
	RemainingQuantity float64 `json:"remaining_quantity" validate:"gte=0"`

	// Signal contains the original signal that generated this position.
	// This field is required and provides context for why this position was opened.
	// The signal is used for tracking and analysis, but not for updating the position.
	Signal Signal `json:"signal" validate:"required"`

	// CreatedAt is the timestamp when the order was first created.
	// This field is automatically set when the order is instantiated.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to the order.
	// This field is updated whenever any order field changes (status, fills, etc.).
	UpdatedAt time.Time `json:"updated_at"`
}

// NewOrder creates a new Order with default values
func NewOrder(side OrderSide, orderType OrderType, quantity float64, price float64, signal Signal) *Order {
	now := time.Now()
	return &Order{
		ID:                generateOrderID(),
		Side:              side,
		Type:              orderType,
		Status:            OrderStatusPending,
		Quantity:          quantity,
		Price:             price,
		FilledQuantity:    0,
		RemainingQuantity: quantity,
		Signal:            signal,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// generateOrderID generates a unique order ID
func generateOrderID() string {
	return fmt.Sprintf("order_%d", time.Now().UnixNano())
}

// IsFilled returns true if the order is completely filled
func (o *Order) IsFilled() bool {
	return o.Status == OrderStatusFilled || o.FilledQuantity >= o.Quantity
}

// IsPartiallyFilled returns true if the order is partially filled
func (o *Order) IsPartiallyFilled() bool {
	return o.Status == OrderStatusPartiallyFilled || (o.FilledQuantity > 0 && o.FilledQuantity < o.Quantity)
}

// IsPending returns true if the order is pending
func (o *Order) IsPending() bool {
	return o.Status == OrderStatusPending
}

// IsCancelled returns true if the order is cancelled
func (o *Order) IsCancelled() bool {
	return o.Status == OrderStatusCancelled
}

// IsRejected returns true if the order is rejected
func (o *Order) IsRejected() bool {
	return o.Status == OrderStatusRejected
}

// IsExpired returns true if the order is expired
func (o *Order) IsExpired() bool {
	return o.Status == OrderStatusExpired
}

// GetFillPercentage returns the percentage of the order that has been filled
func (o *Order) GetFillPercentage() float64 {
	if o.Quantity == 0 {
		return 0
	}
	return (o.FilledQuantity / o.Quantity) * 100
}

// UpdateStatus updates the order status and sets the updated timestamp
func (o *Order) UpdateStatus(status OrderStatus) {
	o.Status = status
	o.UpdatedAt = time.Now()
}

// Fill updates the filled quantity and recalculates remaining quantity
func (o *Order) Fill(fillQuantity float64) error {
	// Validate
	if fillQuantity <= 0 {
		return errors.New("fill quantity must be greater than 0")
	}
	if o.FilledQuantity+fillQuantity > o.Quantity {
		return errors.New("fill quantity would exceed total order quantity")
	}

	o.FilledQuantity += fillQuantity
	o.RemainingQuantity = o.Quantity - o.FilledQuantity
	o.UpdatedAt = time.Now()

	// Update status based on fill
	if o.FilledQuantity >= o.Quantity { // TODO: Can't fill more thatn position quantity
		o.Status = OrderStatusFilled
	} else if o.FilledQuantity > 0 {
		o.Status = OrderStatusPartiallyFilled
	}

	return nil
}

// GetTotalValue returns the total value of the order (quantity * price)
func (o *Order) GetTotalValue() float64 {
	return o.Quantity * o.Price
}

// GetFilledValue returns the value of the filled portion of the order
func (o *Order) GetFilledValue() float64 {
	return o.FilledQuantity * o.Price
}

// GetRemainingValue returns the value of the remaining portion of the order
func (o *Order) GetRemainingValue() float64 {
	return o.RemainingQuantity * o.Price
}

// CreateTrade creates a new trade from this order
func (o *Order) CreateTrade(quantity float64, price float64, commission float64) *Trade {
	return NewTrade(o.Side, o.Type, quantity, price, o.ID, commission)
}

// IsBuy returns true if the order is a buy order
func (o *Order) IsBuy() bool {
	return o.Side == OrderSideBuy
}

// IsSell returns true if the order is a sell order
func (o *Order) IsSell() bool {
	return o.Side == OrderSideSell
}

// GetSignalType returns the signal type that generated this order
func (o *Order) GetSignalType() SignalType {
	return o.Signal.Type
}

// String returns a string representation of the order
func (o *Order) String() string {
	return fmt.Sprintf("Order{ID: %s, Side: %v, Type: %v, Status: %v, Quantity: %.8f, Price: %.8f}",
		o.ID, o.Side, o.Type, o.Status, o.Quantity, o.Price)
}

// IsMarket returns true if the order type is market
func (ot OrderType) IsMarket() bool {
	return ot == OrderTypeMarket
}

// IsLimit returns true if the order type is limit
func (ot OrderType) IsLimit() bool {
	return ot == OrderTypeLimit
}

// IsStop returns true if the order type is stop
func (ot OrderType) IsStop() bool {
	return ot == OrderTypeStop
}

// IsStopLimit returns true if the order type is stop-limit
func (ot OrderType) IsStopLimit() bool {
	return ot == OrderTypeStopLimit
}

// IsBuy returns true if the order side is buy
func (os OrderSide) IsBuy() bool {
	return os == OrderSideBuy
}

// IsSell returns true if the order side is sell
func (os OrderSide) IsSell() bool {
	return os == OrderSideSell
}

// GetOpposite returns the opposite order side
func (os OrderSide) GetOpposite() OrderSide {
	if os == OrderSideBuy {
		return OrderSideSell
	}
	return OrderSideBuy
}

// GetPositionSide returns the corresponding position side
func (os OrderSide) GetPositionSide() PositionSide {
	if os == OrderSideBuy {
		return PositionSideLong
	}
	return PositionSideShort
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
