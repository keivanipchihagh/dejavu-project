package models

import (
	"fmt"
	"strings"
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
	signalTypes := map[string]SignalType{
		"BUY":  SignalTypeBuy,
		"SELL": SignalTypeSell,
		"HOLD": SignalTypeHold,
	}

	s = strings.ToUpper(s)
	st, ok := signalTypes[s]
	if !ok {
		return SignalTypeHold, fmt.Errorf("invalid signal type: %s", s)
	}
	return st, nil
}

// String returns a string representation of the SignalType
func (st SignalType) String() string {
	return [...]string{"BUY", "SELL", "HOLD"}[st]
}
