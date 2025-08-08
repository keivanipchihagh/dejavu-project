package models

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type OrderEvent struct {
	Timestamp time.Time   `json:"timestamp"`
	Event     string      `json:"event"`
	OldStatus OrderStatus `json:"old_status,omitempty"`
	NewStatus OrderStatus `json:"new_status,omitempty"`
	Details   string      `json:"details,omitempty"`
}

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

	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	Events []OrderEvent `json:"events,omitempty"`

	mu sync.RWMutex
}

// NewOrder creates a new Order with default values
func NewOrder(side OrderSide, orderType OrderType, quantity float64, price float64, signal Signal) (*Order, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}

	switch orderType {
	case OrderTypeMarket:
		// Price can be 0 for market orders initially, as it's filled at market price.
	case OrderTypeLimit, OrderTypeStopLimit:
		if price <= 0 {
			return nil, fmt.Errorf("limit and stop-limit orders require a price greater than 0")
		}
	case OrderTypeStop:
		// Stop orders might have a price of 0 initially, and stopPrice set later.
		// Validation for StopPrice will happen when it's set.
	default:
		return nil, fmt.Errorf("invalid order type: %v", orderType)
	}

	now := time.Now()
	return &Order{
		ID:                fmt.Sprintf("order_%s", uuid.NewString()),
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
	}, nil
}

func NewMarketOrder(side OrderSide, quantity float64, signal Signal) (*Order, error) {
	return NewOrder(side, OrderTypeMarket, quantity, 0, signal)
}

func NewLimitOrder(side OrderSide, quantity, price float64, signal Signal) (*Order, error) {
	return NewOrder(side, OrderTypeLimit, quantity, price, signal)
}

func NewStopOrder(side OrderSide, quantity, stopPrice float64, signal Signal) (*Order, error) {
	order, err := NewOrder(side, OrderTypeStop, quantity, 0, signal)
	if err != nil {
		return nil, err
	}
	order.StopPrice = stopPrice
	return order, nil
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
func (o *Order) Fill(fillQuantity float64, fillPrice float64) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	// Validate
	if fillQuantity <= 0 {
		return errors.New("fill quantity must be greater than 0")
	}
	if o.FilledQuantity+fillQuantity > o.Quantity {
		return errors.New("fill quantity would exceed total order quantity")
	}
	if !o.Status.IsActive() {
		return errors.New("cannot fill inactive order")
	}

	o.FilledQuantity += fillQuantity
	o.RemainingQuantity = o.Quantity - o.FilledQuantity
	o.UpdatedAt = time.Now()

	// Update average fill price
	if o.Type == OrderTypeMarket {
		o.Price = fillPrice
	}

	// Update status
	if o.RemainingQuantity == 0 {
		o.Status = OrderStatusFilled
	} else {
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
func (o *Order) CreateTrade(quantity float64, price float64, commission float64) (*Trade, error) {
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

func (o *Order) IsExpiredAt(t time.Time) bool {
	return o.ExpiresAt != nil && t.After(*o.ExpiresAt)
}

// Cancel order functionality
func (o *Order) Cancel(reason string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.Status.IsActive() {
		return errors.New("cannot cancel inactive order")
	}

	o.Status = OrderStatusCancelled
	o.UpdatedAt = time.Now()
	o.AddEvent("CANCEL", reason)
	return nil
}

// Reject order functionality
func (o *Order) Reject(reason string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if o.Status != OrderStatusPending {
		return errors.New("can only reject pending orders")
	}

	o.Status = OrderStatusRejected
	o.UpdatedAt = time.Now()
	o.AddEvent("REJECT", reason)
	return nil
}

func (o *Order) AddEvent(event string, details string) {
	o.mu.Lock()
	defer o.mu.Unlock()

	oldStatus := o.Status
	o.Events = append(o.Events, OrderEvent{
		Timestamp: time.Now(),
		Event:     event,
		OldStatus: oldStatus,
		NewStatus: o.Status,
		Details:   details,
	})
}
