package models

import (
	"fmt"
)

// PositionSide represents the side of a position (long or short)
type PositionSide int

const (
	// PositionSideLong represents a long position
	PositionSideLong PositionSide = iota
	// PositionSideShort represents a short position
	PositionSideShort
)

// String returns the string representation of PositionSide
func (ps PositionSide) String() string {
	switch ps {
	case PositionSideLong:
		return "LONG"
	case PositionSideShort:
		return "SHORT"
	default:
		return fmt.Sprintf("PositionSide(%d)", int(ps))
	}
}

// IsValid checks if the PositionSide value is valid
func (ps PositionSide) IsValid() bool {
	switch ps {
	case PositionSideLong, PositionSideShort:
		return true
	default:
		return false
	}
}

// ParsePositionSide converts a string to PositionSide
func ParsePositionSide(s string) (PositionSide, error) {
	sides := map[string]PositionSide{
		"LONG":  PositionSideLong,
		"SHORT": PositionSideShort,
	}

	side, ok := sides[s]
	if !ok {
		return PositionSideLong, fmt.Errorf("invalid PositionSide string: %s", s)
	}
	return side, nil
}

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
