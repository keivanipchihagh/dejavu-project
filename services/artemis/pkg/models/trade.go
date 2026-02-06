package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Trade struct {
	Id         uuid.UUID `json:"id" validate:"required"`
	Side       OrderSide `json:"side" validate:"required"`
	Quantity   float64   `json:"quantity" validate:"required,gt=0"`
	Price      float64   `json:"price" validate:"required,gt=0"`
	Commission float64   `json:"commission" validate:"required,gte=0"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewTrade creates a new Trade instance.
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
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidTradeCommission, commission)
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

// GetTotalValue returns the total value of the trade before commission.
func (t *Trade) GetTotalValue() float64 {
	return t.Quantity * t.Price
}

// GetNetValue returns the net value of the trade after commission.
func (t *Trade) GetNetValue() float64 {
	return t.GetTotalValue() - t.Commission
}

// IsBuy returns true if the trade is to buy.
func (t *Trade) IsBuy() bool {
	return t.Side == OrderSideBuy
}

// IsSell returns true if the trade is to sell.
func (t *Trade) IsSell() bool {
	return t.Side == OrderSideSell
}

func (t *Trade) String() string {
	return fmt.Sprintf(
		"Trade{Id: %s, Side: %s, Quantity: %g, Price: %g, Commission: %g}",
		t.Id, t.Side, t.Quantity, t.Price, t.Commission,
	)
}
