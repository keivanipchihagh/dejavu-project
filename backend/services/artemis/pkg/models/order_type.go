package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type OrderType int

// Values start at 1 so the zero value (0) is reserved for "unspecified".
// Mirrors the proto OrderType enum.
const (
	// OrderTypeUnspecified is the zero value; never written deliberately.
	OrderTypeUnspecified OrderType = iota

	// OrderTypeMarket indicates the order will execute immediately at the
	// current best available price.
	OrderTypeMarket
)

// IsMarketOrder returns whether the order is a market order.
func (o OrderType) IsMarketOrder() bool {
	return o == OrderTypeMarket
}

func (o OrderType) String() string {
	switch o {
	case OrderTypeMarket:
		return "market"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownOrderType, o))
	}
}
