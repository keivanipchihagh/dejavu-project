package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type OrderType int

const (
	// OrderTypeMarket indicates the order will execute immediately at the
	// current best available price.
	OrderTypeMarket OrderType = iota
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
