package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

// Trade represents a completed trading transaction that results from order execution.
type Trade struct {
	// Unique identifier for this specific trade execution
	Id uuid.UUID `json:"id" validate:"required"`

	// Whether this was a buy or sell trade execution
	Side OrderSide `json:"side" validate:"required"`

	// Order type that generated this trade (market, limit, stop)
	Type OrderType `json:"type" validate:"required"`

	// Amount that was actually executed in this trade
	Quantity decimal.Decimal `json:"quantity" validate:"required,gt=0"`

	// Actual execution price at which the trade occurred
	Price decimal.Decimal `json:"price" validate:"required,gt=0"`

	// Total trading fees charged for this specific trade
	Commission decimal.Decimal `json:"commission" validate:"gte=0"`

	// Exact time when this trade was executed on the exchange
	Timestamp time.Time `json:"timestamp" validate:"required"`

	// Profit and loss (PnL) of this trade
	PnL decimal.Decimal `json:"pnl"`

	// Unique identifier of the order that generated this trade
	OrderId uuid.UUID `json:"order_id" validate:"required"`

	// When this trade record was first created in the system
	CreatedAt time.Time `json:"created_at"`

	// Last modification timestamp
	UpdatedAt time.Time `json:"updated_at"`
}

// NewTrade creates a new Trade with default values and validation.
// This constructor ensures all required fields are properly initialized
// and validates the input parameters according to business rules.
func NewTrade(side OrderSide, orderType OrderType, quantity decimal.Decimal, price decimal.Decimal, orderId uuid.UUID, commission decimal.Decimal) (*Trade, error) {
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}
	if price.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("price must be greater than 0")
	}
	if orderId == uuid.Nil {
		return nil, fmt.Errorf("order ID cannot be empty")
	}
	if commission.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("commission cannot be negative")
	}

	now := time.Now()
	trade := &Trade{
		Id:         uuid.New(),
		Side:       side,
		Type:       orderType,
		Quantity:   quantity,
		Price:      price,
		Commission: commission,
		Timestamp:  now,
		OrderId:    orderId,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	logrus.Debugf("Trade created: %v", trade)
	return trade, nil
}

// GetTotalValue returns the total value of the trade (quantity * price)
func (t *Trade) GetTotalValue() decimal.Decimal {
	return t.Quantity.Mul(t.Price)
}

// GetNetValue returns the net value of the trade after commission
func (t *Trade) GetNetValue() decimal.Decimal {
	return t.GetTotalValue().Sub(t.Commission)
}

// IsBuy returns true if the trade is a buy trade
func (t *Trade) IsBuy() bool {
	return t.Side == OrderSideBuy
}

// IsSell returns true if the trade is a sell trade
func (t *Trade) IsSell() bool {
	return t.Side == OrderSideSell
}

// GetPositionSide returns the position side that this trade would create or modify
func (t *Trade) GetPositionSide() PositionSide {
	switch t.Side {
	case OrderSideBuy:
		return PositionSideLong
	case OrderSideSell:
		return PositionSideShort
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderSide, int(t.Side)))
	}
}

// GetCommissionPercentage returns the commission as a percentage of the total trade value
func (t *Trade) GetCommissionPercentage() decimal.Decimal {
	if t.GetTotalValue().Equal(decimal.Zero) {
		return decimal.Zero
	}
	return t.Commission.Div(t.GetTotalValue()).Mul(decimal.NewFromInt(100))
}

// String returns a string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf("Trade{Id: %s, Side: %v, Type: %v, Quantity: %s, Price: %s, Commission: %s}",
		t.Id, t.Side, t.Type, t.Quantity.String(), t.Price.String(), t.Commission.String())
}
