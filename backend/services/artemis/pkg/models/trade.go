package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// Trade is a single fill record for an Order. Quantity is always positive;
// direction is carried by Side (mirroring the parent Order.Side). This keeps
// commission strictly non-negative and avoids the foot-gun where a signed
// quantity silently inverts the commission sign.
type Trade struct {
	Id         uuid.UUID `json:"id" validate:"required"`
	Side       OrderSide `json:"side" validate:"required"`
	Quantity   float64   `json:"quantity" validate:"required,gt=0"`
	Price      float64   `json:"price" validate:"required,gt=0"`
	Commission float64   `json:"commission" validate:"gte=0"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewTrade creates a new Trade. Quantity must be positive; pass the side
// explicitly. Commission must be non-negative.
func NewTrade(
	side OrderSide,
	quantity float64,
	price float64,
	commission float64,
	createdAt time.Time,
) (*Trade, error) {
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

// GetTotalValue returns the gross notional of the trade (qty × price).
func (t *Trade) GetTotalValue() float64 {
	return t.Quantity * t.Price
}

// GetNetValue returns the net cash impact of the trade for the trader:
//
//	buy  → −(qty × price + commission) (cash out)
//	sell → +(qty × price − commission) (cash in)
func (t *Trade) GetNetValue() float64 {
	gross := t.GetTotalValue()
	if t.Side.IsBuy() {
		return -(gross + t.Commission)
	}
	return gross - t.Commission
}

// IsBuy returns true if the trade is a buy.
func (t *Trade) IsBuy() bool { return t.Side.IsBuy() }

// IsSell returns true if the trade is a sell.
func (t *Trade) IsSell() bool { return t.Side.IsSell() }

func (t *Trade) String() string {
	return fmt.Sprintf(
		"Trade{Id: %s, Side: %s, Quantity: %g, Price: %g, Commission: %g}",
		t.Id, t.Side, t.Quantity, t.Price, t.Commission,
	)
}
