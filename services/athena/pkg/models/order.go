package models

import (
	"errors"
	"time"
)

// Order represents a trading order with all its associated metadata
type Order struct {
	ID                string      `json:"id" validate:"required"`
	Symbol            string      `json:"symbol" validate:"required"`
	Side              OrderSide   `json:"side" validate:"required"`
	Type              OrderType   `json:"type" validate:"required"`
	Status            OrderStatus `json:"status" validate:"required"`
	Quantity          float64     `json:"quantity" validate:"required,gt=0"`
	Price             float64     `json:"price" validate:"gte=0"`
	StopPrice         float64     `json:"stop_price,omitempty" validate:"gte=0"`
	Commission        float64     `json:"commission" validate:"gte=0"`
	FilledQuantity    float64     `json:"filled_quantity" validate:"gte=0"`
	RemainingQuantity float64     `json:"remaining_quantity" validate:"gte=0"`
	Strategy          Strategy    `json:"strategy" validate:"required"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

// NewOrder creates a new Order with default values
func NewOrder(symbol string, side OrderSide, orderType OrderType, quantity float64, price float64, strategy Strategy) *Order {
	now := time.Now()
	return &Order{
		Symbol:            symbol,
		Side:              side,
		Type:              orderType,
		Status:            OrderStatusPending,
		Quantity:          quantity,
		Price:             price,
		FilledQuantity:    0,
		RemainingQuantity: quantity,
		Strategy:          strategy,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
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

	if err := o.Strategy.Validate(); err != nil {
		return errors.New("invalid strategy: " + err.Error())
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
