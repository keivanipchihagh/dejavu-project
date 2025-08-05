package models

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

// IsHold returns true if the signal is a hold signal
func (st SignalType) IsHold() bool {
	return st == SignalTypeHold
}
