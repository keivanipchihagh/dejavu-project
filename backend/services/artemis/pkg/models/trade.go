package models

import (
	"fmt"
	"time"
)

// Trade is a single fill record for an Order. Quantity is always positive;
// direction is carried by Side (mirroring the parent Order.Side). This keeps
// commission strictly non-negative and avoids the foot-gun where a signed
// quantity silently inverts the commission sign.
//
// Id is a per-backtest sequential int32 stamped by the engine. Trades are
// stored by value inside Order.Trades so they share the order's heap
// allocation rather than each living independently.
type Trade struct {
	Id         int32     `json:"id"`
	Side       OrderSide `json:"side" validate:"required"`
	Quantity   float64   `json:"quantity" validate:"required,gt=0"`
	Price      float64   `json:"price" validate:"required,gt=0"`
	Commission float64   `json:"commission" validate:"gte=0"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewTrade creates a new Trade. Id is supplied by the caller (typically
// from a per-backtest counter). Quantity must be positive; pass the side
// explicitly. Commission must be non-negative.
func NewTrade(
	id int32,
	side OrderSide,
	quantity float64,
	price float64,
	commission float64,
	createdAt time.Time,
) (*Trade, error) {
	return &Trade{
		Id:         id,
		Side:       side,
		Quantity:   quantity,
		Price:      price,
		Commission: commission,
		CreatedAt:  createdAt,
	}, nil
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
		"Trade{Id: %d, Side: %s, Quantity: %g, Price: %g, Commission: %g}",
		t.Id, t.Side, t.Quantity, t.Price, t.Commission,
	)
}
