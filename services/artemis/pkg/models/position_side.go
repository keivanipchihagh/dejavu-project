package models

// PositionSide represents the side of a position (long or short)
type PositionSide int

const (
	// PositionSideLong represents a long position
	PositionSideLong PositionSide = iota
	// PositionSideShort represents a short position
	PositionSideShort
)

// IsLong returns true if the position side is long
func (ps PositionSide) IsLong() bool {
	return ps == PositionSideLong
}

// IsShort returns true if the position side is short
func (ps PositionSide) IsShort() bool {
	return ps == PositionSideShort
}

// GetOpposite returns the opposite position side
func (ps PositionSide) GetOpposite() PositionSide {
	if ps == PositionSideLong {
		return PositionSideShort
	}
	return PositionSideLong
}

// GetOrderSide returns the corresponding order side
func (ps PositionSide) GetOrderSide() OrderSide {
	if ps == PositionSideLong {
		return OrderSideBuy
	}
	return OrderSideSell
}
