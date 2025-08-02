package models

import (
	"errors"
	"fmt"
	"time"
)

// Order represents a trading order with all its associated details and metadata.
// This struct is used for creating, tracking, and managing trading orders across
// different markets and trading strategies.
type Order struct {
	// ID is the unique identifier for the order.
	// This field is required and must be a non-empty string.
	ID string `json:"id" validate:"required"`

	// Symbol represents the trading instrument (e.g., "AAPL", "BTC/USD", "EUR/GBP").
	// This field is required and specifies which asset the order is for.
	Symbol string `json:"symbol" validate:"required"`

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

	// Commission represents the trading fees charged for this order.
	// This includes broker fees, exchange fees, and any other transaction costs.
	// Must be greater than or equal to 0.
	Commission float64 `json:"commission" validate:"gte=0"`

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
func NewOrder(symbol string, side OrderSide, orderType OrderType, quantity float64, price float64, signal Signal) *Order {
	now := time.Now()
	return &Order{
		ID:                generateOrderID(),
		Symbol:            symbol,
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

// Validate performs validation on the order
func (o *Order) Validate() error {
	if o.ID == "" {
		return errors.New("order ID is required")
	}

	if o.Symbol == "" {
		return errors.New("symbol is required")
	}

	if !o.Side.IsValid() {
		return errors.New("invalid order side")
	}

	if !o.Type.IsValid() {
		return errors.New("invalid order type")
	}

	if !o.Status.IsValid() {
		return errors.New("invalid order status")
	}

	if o.Quantity <= 0 {
		return errors.New("quantity must be greater than 0")
	}

	if o.Price < 0 {
		return errors.New("price cannot be negative")
	}

	if o.StopPrice < 0 {
		return errors.New("stop price cannot be negative")
	}

	if o.Commission < 0 {
		return errors.New("commission cannot be negative")
	}

	if o.FilledQuantity < 0 {
		return errors.New("filled quantity cannot be negative")
	}

	if o.RemainingQuantity < 0 {
		return errors.New("remaining quantity cannot be negative")
	}

	if o.FilledQuantity > o.Quantity {
		return errors.New("filled quantity cannot exceed total quantity")
	}

	if o.FilledQuantity+o.RemainingQuantity != o.Quantity {
		return errors.New("filled and remaining quantities must sum to total quantity")
	}

	return nil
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
	if o.FilledQuantity >= o.Quantity {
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
	return NewTrade(o.Symbol, o.Side, o.Type, quantity, price, o.ID, commission)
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
	return fmt.Sprintf("Order{ID: %s, Symbol: %s, Side: %s, Type: %s, Status: %s, Quantity: %.8f, Price: %.8f}",
		o.ID, o.Symbol, o.Side.String(), o.Type.String(), o.Status.String(), o.Quantity, o.Price)
}
