package models

import (
	"fmt"
)

// SignalType represents the type of trading signal
type SignalType int

const (
	// SignalTypeBuy represents a buy signal
	SignalTypeBuy SignalType = iota
	// SignalTypeSell represents a sell signal
	SignalTypeSell
	// SignalTypeHold represents a hold signal (no action)
	SignalTypeHold
)

// IsValid checks if the SignalType value is valid
func (st SignalType) IsValid() bool {
	switch st {
	case SignalTypeBuy, SignalTypeSell, SignalTypeHold:
		return true
	default:
		return false
	}
}

// IsActionable returns true if the signal requires action (not hold)
func (st SignalType) IsActionable() bool {
	return st != SignalTypeHold
}

// IsBuy returns true if the signal is a buy signal
func (st SignalType) IsBuy() bool {
	return st == SignalTypeBuy
}

// IsSell returns true if the signal is a sell signal
func (st SignalType) IsSell() bool {
	return st == SignalTypeSell
}

// ParseSignalType converts a string to SignalType
func ParseSignalType(s string) (SignalType, error) {
	switch s {
	case "BUY":
		return SignalTypeBuy, nil
	case "SELL":
		return SignalTypeSell, nil
	case "HOLD":
		return SignalTypeHold, nil
	default:
		return SignalTypeHold, fmt.Errorf("invalid signal type: %s", s)
	}
}

func (st SignalType) String() string {
	switch st {
	case SignalTypeBuy:
		return "BUY"
	case SignalTypeSell:
		return "SELL"
	case SignalTypeHold:
		return "HOLD"
	default:
		return fmt.Sprintf("SignalType(%d)", int(st))
	}
}
