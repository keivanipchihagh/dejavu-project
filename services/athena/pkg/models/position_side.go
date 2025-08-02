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

// MarshalJSON implements json.Marshaler interface
func (ps PositionSide) MarshalJSON() ([]byte, error) {
	if !ps.IsValid() {
		return nil, fmt.Errorf("invalid PositionSide: %d", int(ps))
	}
	return json.Marshal(ps.String())
}

// UnmarshalJSON implements json.Unmarshaler interface
func (ps *PositionSide) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	switch s {
	case "LONG":
		*ps = PositionSideLong
	case "SHORT":
		*ps = PositionSideShort
	default:
		return fmt.Errorf("invalid PositionSide string: %s", s)
	}
	return nil
}

// ParsePositionSide converts a string to PositionSide
func ParsePositionSide(s string) (PositionSide, error) {
	switch s {
	case "LONG":
		return PositionSideLong, nil
	case "SHORT":
		return PositionSideShort, nil
	default:
		return PositionSideLong, fmt.Errorf("invalid PositionSide string: %s", s)
	}
}

// ToInt converts PositionSide to integer
func (ps PositionSide) ToInt() int {
	return int(ps)
}
