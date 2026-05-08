package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
)

// Order represents a trading order. Quantity is always positive; direction
// is carried by Side. The engine and all consumers rely on this invariant.
//
// Id is a per-backtest sequential int32 (1, 2, 3, ...). It is stamped by
// the backtest engine, not by NewOrder, so that ID assignment stays a
// concern of the orchestrator and the model stays trivially constructible
// in tests and fixtures. Id is unique within a single Backtest, not
// globally — IDs collide across backtests by design.
type Order struct {
	Id            int32       `json:"id"`
	Side          OrderSide   `json:"side" validate:"required"`
	Type          OrderType   `json:"type" validate:"required"`
	Status        OrderStatus `json:"status" validate:"required"`
	Quantity      float64     `json:"quantity" validate:"required,gt=0"`
	Price         float64     `json:"price" validate:"gte=0,required"`
	CommissionPtc float64     `json:"commission_ptc" validate:"gte=0,lte=1,required"`
	CreatedAt     time.Time   `json:"created_at" validate:"required"`
	FilledAt      *time.Time  `json:"filled_at"`
	CancelledAt   *time.Time  `json:"cancelled_at,omitempty"`
	RejectedAt    *time.Time  `json:"rejected_at,omitempty"`
	Trades        []Trade     `json:"trades,omitempty"`
}

// NewOrder creates a new order. Id is supplied by the caller (typically
// from a per-backtest counter). Trades is pre-sized to cap=1 because
// market orders fill in exactly one trade; reserving the slot avoids the
// slice-grow allocation on the first append.
func NewOrder(
	id int32,
	price float64,
	quantity float64,
	side OrderSide,
	orderType OrderType,
	commissionPtc float64,
	createdAt time.Time,
) (*Order, error) {
	return &Order{
		Id:            id,
		Side:          side,
		Type:          orderType,
		Status:        OrderStatusPending,
		Quantity:      quantity,
		Price:         price,
		CommissionPtc: commissionPtc,
		CreatedAt:     createdAt,
		Trades:        make([]Trade, 0, 1),
	}, nil
}

// NewMarketOrder creates a market order and fills it immediately at the
// supplied price. orderId is the order's id; tradeId is the id stamped on
// the trade emitted by the fill.
func NewMarketOrder(orderId, tradeId int32, price float64, quantity float64, side OrderSide, commissionPtc float64, createdAt time.Time) (*Order, error) {
	order, err := NewOrder(orderId, price, quantity, side, OrderTypeMarket, commissionPtc, createdAt)
	if err != nil {
		return nil, err
	}
	if err := order.Fill(tradeId, price, createdAt); err != nil {
		return nil, err
	}
	return order, nil
}

// Fill marks the order as filled at the given price and creates the
// corresponding Trade. tradeId is the id stamped on the new trade.
// Commission is non-negative regardless of side.
func (o *Order) Fill(tradeId int32, price float64, filledAt time.Time) error {
	if !o.Status.IsPending() {
		return fmt.Errorf("%w: %v", pkg.ErrInvalidOrderStatus, "can only fill pending orders")
	}

	commission := o.Quantity * price * o.CommissionPtc
	trade, err := NewTrade(tradeId, o.Side, o.Quantity, price, commission, filledAt)
	if err != nil {
		return err
	}

	o.Price = price
	o.Status = OrderStatusFilled
	o.FilledAt = &filledAt
	o.Trades = append(o.Trades, *trade)
	return nil
}

// Cancel sets the order status to cancelled.
func (o *Order) Cancel(cancelledAt time.Time) error {
	if !o.Status.IsPending() {
		return fmt.Errorf("%w: %s", pkg.ErrInvalidOrderStatus, "can only cancel pending orders")
	}
	o.Status = OrderStatusCancelled
	o.CancelledAt = &cancelledAt
	return nil
}

// Reject sets the order status to rejected.
func (o *Order) Reject(rejectedAt time.Time) error {
	if !o.Status.IsPending() {
		return fmt.Errorf("%w: %s", pkg.ErrInvalidOrderStatus, "can only reject pending orders")
	}
	o.Status = OrderStatusRejected
	o.RejectedAt = &rejectedAt
	return nil
}

// GetTotalValue returns the total value of the order.
func (o *Order) GetTotalValue() float64 {
	return o.Quantity * o.Price
}

func (o *Order) String() string {
	return fmt.Sprintf(
		"Order{Id: %d, Side: %s, Type: %s, Status: %s, Quantity: %g, Price: %g}",
		o.Id, o.Side, o.Type, o.Status, o.Quantity, o.Price,
	)
}
