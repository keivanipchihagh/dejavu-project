package order

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models/trade"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Order struct {
	Id            uuid.UUID   `json:"id" validate:"required"`
	Side          OrderSide   `json:"side" validate:"required"`
	Type          OrderType   `json:"type" validate:"required"`
	Status        OrderStatus `json:"status" validate:"required"`
	Quantity      float64     `json:"quantity" validate:"required"`
	Price         float64     `json:"price" validate:"gte=0,required"`
	CommissionPtc float64     `json:"commission_ptc" validate:"gte=0,lte=1,required"`
	CreatedAt     time.Time   `json:"created_at" validate:"required"`
	FilledAt      *time.Time  `json:"filled_at"`
	CancelledAt   *time.Time  `json:"cancelled_at,omitempty"`
	RejectedAt    *time.Time  `json:"rejected_at,omitempty"`
}

// NewOrder creates a new order.
func NewOrder(
	price float64,
	quantity float64,
	side OrderSide,
	orderType OrderType,
	commissionPtc float64,
	createdAt time.Time,
) (*Order, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}

	order := &Order{
		Id:            uuid.New(),
		Side:          side,
		Type:          orderType,
		Status:        OrderStatusPending,
		Quantity:      quantity,
		Price:         price,
		CommissionPtc: commissionPtc,
		CreatedAt:     createdAt,
	}
	logrus.Debugf("Order created: %v", order)
	return order, nil
}

// NewMarketOrder creates a market order.
func NewMarketOrder(price float64, quantity float64, side OrderSide, commissionPtc float64, createdAt time.Time) (*Order, *trade.Trade, error) {
	order, err := NewOrder(price, quantity, side, OrderTypeMarket, commissionPtc, createdAt)
	if err != nil {
		return nil, nil, err
	}

	// Execute the market order immediately
	trade, err := order.Fill(price, createdAt)
	if err != nil {
		return nil, nil, err
	}

	return order, trade, nil
}

// Fill updates the filled quantity and creates a trade.
func (o *Order) Fill(price float64, filledAt time.Time) (*trade.Trade, error) {
	if !o.Status.IsPending() {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidOrderStatus, "can only fill pending orders")
	}

	// Create the trade
	commission := (o.Quantity * price) * o.CommissionPtc
	trade, err := trade.NewTrade(o.Quantity, price, commission, filledAt)
	if err != nil {
		return nil, err
	}

	o.Price = price
	o.Status = OrderStatusFilled
	o.FilledAt = &filledAt
	return trade, nil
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
		"Order{Id: %s, Side: %s, Type: %s, Status: %s, Quantity: %g, Price: %g}",
		o.Id,
		o.Side,
		o.Type,
		o.Status,
		o.Quantity,
		o.Price,
	)
}
