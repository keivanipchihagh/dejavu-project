package models

type OrderType int // OrderType represents the type of an order

// Order Type
const (
	OrderTypeMarket    OrderType = iota // OrderTypeMarket represents a market order
	OrderTypeLimit                      // OrderTypeLimit represents a limit order
	OrderTypeStop                       // OrderTypeStop represents a stop order
	OrderTypeStopLimit                  // OrderTypeStopLimit represents a stop-limit order
)

// IsMarket returns true if the order type is market
func (ot OrderType) IsMarket() bool {
	return ot == OrderTypeMarket
}

// IsLimit returns true if the order type is limit
func (ot OrderType) IsLimit() bool {
	return ot == OrderTypeLimit
}

// IsStop returns true if the order type is stop
func (ot OrderType) IsStop() bool {
	return ot == OrderTypeStop
}

// IsStopLimit returns true if the order type is stop-limit
func (ot OrderType) IsStopLimit() bool {
	return ot == OrderTypeStopLimit
}

func (ot OrderType) String() string {
	switch ot {
	case OrderTypeMarket:
		return "Market"
	case OrderTypeLimit:
		return "Limit"
	case OrderTypeStop:
		return "Stop"
	case OrderTypeStopLimit:
		return "StopLimit"
	default:
		return "Unknown"
	}
}
