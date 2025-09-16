package models

import (
	"fmt"
	"sync"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type (
	OrderType   int
	OrderSide   int
	OrderStatus int
)

const (
	// OrderTypeMarket indicates the order will execute immediately at the
	// current best available price.
	OrderTypeMarket OrderType = iota

	// OrderTypeLimit indicates the order will execute at a specified price or
	// better. It may remain open until matched or cancelled.
	OrderTypeLimit

	// OrderTypeStop indicates the order will convert to a market order once
	// a specified stop price is reached.
	OrderTypeStop

	// OrderTypeStopLimit indicates the order will convert to a limit order
	// with a specified limit price once the stop price is reached.
	OrderTypeStopLimit
)

const (
	// OrderSideBuy indicates the order will purchase the underlying asset.
	// This typically opens or increases a long position.
	OrderSideBuy OrderSide = iota

	// OrderSideSell indicates the order will sell the underlying asset.
	// This typically opens or increases a short position, or closes a long.
	OrderSideSell
)

const (
	// OrderStatusPending indicates the order has been received by the system
	// and is awaiting matching or execution.
	OrderStatusPending OrderStatus = iota

	// OrderStatusFilled indicates the order has been completely executed
	// at the desired price(s) and quantity.
	OrderStatusFilled

	// OrderStatusCancelled indicates the order was explicitly cancelled
	// by the user or the system before it could be fully executed.
	OrderStatusCancelled

	// OrderStatusRejected indicates the order failed validation or was
	// refused by the exchange/broker.
	OrderStatusRejected

	// OrderStatusExpired indicates the order reached its time-in-force limit
	// (e.g., GTC, IOC, FOK) without full execution and was removed.
	OrderStatusExpired
)

// Order represents a trading order with all its associated details and metadata.
type Order struct {
	// Unique identifier for the order
	Id uuid.UUID `json:"id" validate:"required"`

	// Whether this is a buy or sell order
	Side OrderSide `json:"side" validate:"required"`

	// Order type (market, limit, stop, stop-limit)
	Type OrderType `json:"type" validate:"required"`

	// Current state of the order (pending, filled, cancelled)
	Status OrderStatus `json:"status" validate:"required"`

	// Total amount to buy or sell
	Quantity decimal.Decimal `json:"quantity" validate:"required"`

	// Limit price for limit orders, execution price for market orders
	Price decimal.Decimal `json:"price" validate:"gte=0"`

	// When the order was first created
	CreatedAt time.Time `json:"created_at"`

	// Timestamp when the order was filled
	FilledAt *time.Time `json:"filled_at"`

	// Optional expiration timestamp
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	mu sync.RWMutex
}

// NewOrder creates a new Order with default values
func NewOrder(
	price decimal.Decimal,
	quantity decimal.Decimal,
	side OrderSide,
	orderType OrderType,
	takeProfit *decimal.Decimal,
	stopLoss *decimal.Decimal,
	createdAt time.Time,
) (*Order, error) {

	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidPrice, price)
	}
	if takeProfit != nil && side == OrderSideBuy && takeProfit.LessThan(price) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidTakeProfit, takeProfit)
	}
	if takeProfit != nil && side == OrderSideSell && takeProfit.GreaterThan(price) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidTakeProfit, takeProfit)
	}
	if stopLoss != nil && side == OrderSideBuy && stopLoss.LessThan(price) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidStopLoss, stopLoss)
	}
	if stopLoss != nil && side == OrderSideSell && stopLoss.GreaterThan(price) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidStopLoss, stopLoss)
	}

	order := &Order{
		Id:        uuid.New(),
		Side:      side,
		Type:      orderType,
		Status:    OrderStatusPending,
		Quantity:  quantity,
		Price:     price,
		CreatedAt: createdAt,
	}
	logrus.Debugf("Order created: %v", order)
	return order, nil
}

// NewMarketOrder creates and fills a market order
func NewMarketOrder(price, quantity, commissionPtc decimal.Decimal, side OrderSide, createdAt time.Time) (*Order, *Trade, error) {
	// Create the order
	order, err := NewOrder(price, quantity, side, OrderTypeMarket, nil, nil, createdAt)
	if err != nil {
		return nil, nil, err
	}

	totalValue := order.GetTotalValue()
	commission := totalValue.Mul(commissionPtc)
	quantity = totalValue.Sub(commission).Div(price) // Quantity after commission

	// Fill the order
	trade, err := order.Fill(quantity, price, commission, createdAt)
	if err != nil {
		return nil, nil, err
	}

	return order, trade, nil
}

// Fill updates the filled quantity and recalculates remaining quantity
func (o *Order) Fill(quantity decimal.Decimal, price decimal.Decimal, commission decimal.Decimal, t time.Time) (*Trade, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}
	if !o.IsPending() {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidOrderStatus, o.Status)
	}

	// Create trade
	trade, err := NewTrade(o.Side, quantity, price, commission, t)
	if err != nil {
		return nil, err
	}

	// Update status
	o.Status = OrderStatusFilled
	o.FilledAt = &t

	return trade, nil
}

// Cancel order functionality
func (o *Order) Cancel(reason string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.IsPending() {
		return fmt.Errorf("%w: %s", pkg.ErrInvalidOrderStatus, "can only cancel pending orders")
	}

	o.Status = OrderStatusCancelled
	return nil
}

// Reject order functionality
func (o *Order) Reject(reason string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.IsPending() {
		return fmt.Errorf("%w: %s", pkg.ErrInvalidOrderStatus, "can only reject pending orders")
	}

	o.Status = OrderStatusRejected
	return nil
}

// Expire order functionality
func (o *Order) Expire(expiresAt time.Time) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	if !o.IsPending() {
		return fmt.Errorf("%w: %s", pkg.ErrInvalidOrderStatus, "can only expire pending orders")
	}

	o.Status = OrderStatusExpired
	o.ExpiresAt = &expiresAt

	return nil
}

// GetTotalValue returns the total value of the order (quantity * price)
func (o *Order) GetTotalValue() decimal.Decimal {
	return o.Quantity.Mul(o.Price)
}

// IsMarketOrder returns true if the order is a market order
func (o *Order) IsMarketOrder() bool {
	return o.Type == OrderTypeMarket
}

// IsLimitOrder returns true if the order is a limit order
func (o *Order) IsLimitOrder() bool {
	return o.Type == OrderTypeLimit
}

// IsStopOrder returns true if the order is a stop order
func (o *Order) IsStopOrder() bool {
	return o.Type == OrderTypeStop
}

// IsStopLimitOrder returns true if the order is a stop limit order
func (o *Order) IsStopLimitOrder() bool {
	return o.Type == OrderTypeStopLimit
}

// IsBuy returns true if the order is a buy order
func (o *Order) IsBuy() bool {
	return o.Side == OrderSideBuy
}

// IsSell returns true if the order is a sell order
func (o *Order) IsSell() bool {
	return o.Side == OrderSideSell
}

// IsPending returns true if the order is pending
func (o *Order) IsPending() bool {
	return o.Status == OrderStatusPending
}

// IsFilled returns true if the order is filled
func (o *Order) IsFilled() bool {
	return o.Status == OrderStatusFilled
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

// OppositeOrderSide returns the opposite order side
func (o *Order) OppositeOrderSide() OrderSide {
	if o.IsBuy() {
		return OrderSideSell
	}
	return OrderSideBuy
}

// String returns a string representation of the order
func (o *Order) String() string {
	return fmt.Sprintf("Order{Id: %s, Side: %v, Type: %v, Status: %v, Quantity: %s, Price: %s}",
		o.Id, o.Side, o.Type, o.Status, o.Quantity.String(), o.Price.String(),
	)
}
