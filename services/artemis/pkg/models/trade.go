package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Trade struct {
	// Id is the unique identifier for this specific trade execution.
	Id uuid.UUID `json:"id" validate:"required"`

	// Side indicates whether this was a buy or sell trade execution.
	Side OrderSide `json:"side" validate:"required"`

	// Quantity represents the amount that was actually executed in this trade.
	Quantity float64 `json:"quantity" validate:"required,gt=0"`

	// Price is the actual execution price at which the trade occurred.
	Price float64 `json:"price" validate:"required,gt=0"`

	// Commission represents the total trading fees charged for this specific trade.
	Commission float64 `json:"commission" validate:"gte=0"`

	// CreatedAt is the timestamp when this trade record was first created in the system.
	CreatedAt time.Time `json:"created_at"`
}

// NewTrade creates a new Trade.
func NewTrade(
	side OrderSide,
	quantity float64,
	price float64,
	commission float64,
	createdAt time.Time,
) (*Trade, error) {

	if quantity <= 0 {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}
	if price <= 0 {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidPrice, price)
	}
	if commission < 0 {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidCommission, commission)
	}

	trade := &Trade{
		Id:         uuid.New(),
		Side:       side,
		Quantity:   quantity,
		Price:      price,
		Commission: commission,
		CreatedAt:  createdAt,
	}
	logrus.Debugf("Trade created: %v", trade.String())
	return trade, nil
}

// GetTotalValue returns the total value of the trade (quantity * price)
func (t *Trade) GetTotalValue() float64 {
	return t.Quantity * t.Price
}

// GetNetValue returns the net value of the trade after commission
func (t *Trade) GetNetValue() float64 {
	return t.GetTotalValue() - t.Commission
}

// IsBuy returns true if the trade is a buy trade
func (t *Trade) IsBuy() bool {
	return t.Side == OrderSideBuy
}

// IsSell returns true if the trade is a sell trade
func (t *Trade) IsSell() bool {
	return t.Side == OrderSideSell
}

// String returns a string representation of the trade
func (t *Trade) String() string {
	return fmt.Sprintf(
		"Trade{Id: %s, Side: %s, Quantity: %f, Price: %f, Commission: %f}",
		t.Id,
		orderSideToString(t.Side),
		t.Quantity,
		t.Price,
		t.Commission,
	)
}
