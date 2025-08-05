package models

type OrderSide int // OrderSide represents the side of an order (buy or sell)

// Order Side
const (
	OrderSideBuy  OrderSide = iota // OrderSideBuy represents a buy order
	OrderSideSell                  // OrderSideSell represents a sell order
)

// IsBuy returns true if the order side is buy
func (os OrderSide) IsBuy() bool {
	return os == OrderSideBuy
}

// IsSell returns true if the order side is sell
func (os OrderSide) IsSell() bool {
	return os == OrderSideSell
}

// GetOpposite returns the opposite order side
func (os OrderSide) GetOpposite() OrderSide {
	if os == OrderSideBuy {
		return OrderSideSell
	}
	return OrderSideBuy
}

// GetPositionSide returns the corresponding position side
func (os OrderSide) GetPositionSide() PositionSide {
	if os == OrderSideBuy {
		return PositionSideLong
	}
	return PositionSideShort
}

func (os OrderSide) String() string {
	switch os {
	case OrderSideBuy:
		return "Buy"
	case OrderSideSell:
		return "Sell"
	default:
		return "Unknown"
	}
}
