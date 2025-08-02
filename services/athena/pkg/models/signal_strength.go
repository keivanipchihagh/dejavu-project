package models

import (
	"fmt"
)

// SignalStrength represents the strength of a signal
type SignalStrength int

const (
	// SignalStrengthWeak represents a weak signal
	SignalStrengthWeak SignalStrength = iota
	// SignalStrengthModerate represents a moderate signal
	SignalStrengthModerate
	// SignalStrengthStrong represents a strong signal
	SignalStrengthStrong
	// SignalStrengthVeryStrong represents a very strong signal
	SignalStrengthVeryStrong
)

// String returns the string representation of SignalStrength
func (ss SignalStrength) String() string {
	switch ss {
	case SignalStrengthWeak:
		return "WEAK"
	case SignalStrengthModerate:
		return "MODERATE"
	case SignalStrengthStrong:
		return "STRONG"
	case SignalStrengthVeryStrong:
		return "VERY_STRONG"
	default:
		return fmt.Sprintf("SignalStrength(%d)", int(ss))
	}
}

// IsValid checks if the SignalStrength value is valid
func (ss SignalStrength) IsValid() bool {
	switch ss {
	case SignalStrengthWeak,
		SignalStrengthModerate,
		SignalStrengthStrong,
		SignalStrengthVeryStrong:
		return true
	default:
		return false
	}
}

// ParseSignalStrength converts a string to SignalStrength
func ParseSignalStrength(s string) (SignalStrength, error) {
	strengths := map[string]SignalStrength{
		"WEAK":        SignalStrengthWeak,
		"MODERATE":    SignalStrengthModerate,
		"STRONG":      SignalStrengthStrong,
		"VERY_STRONG": SignalStrengthVeryStrong,
	}

	ss, ok := strengths[s]
	if !ok {
		return SignalStrengthModerate, fmt.Errorf("invalid signal strength: %s", s)
	}
	return ss, nil
}
