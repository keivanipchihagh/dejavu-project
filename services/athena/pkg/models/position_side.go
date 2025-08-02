package models

import (
	"encoding/json"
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
