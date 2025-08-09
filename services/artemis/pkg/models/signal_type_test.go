package models

import (
	"testing"
)

func TestSignalType_IsActionable(t *testing.T) {
	tests := []struct {
		name     string
		signalType SignalType
		expected bool
	}{
		{"Buy signal is actionable", SignalTypeBuy, true},
		{"Sell signal is actionable", SignalTypeSell, true},
		{"Hold signal is not actionable", SignalTypeHold, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalType.IsActionable()
			if result != tt.expected {
				t.Errorf("IsActionable() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalType_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		signalType SignalType
		expected bool
	}{
		{"Buy signal is buy", SignalTypeBuy, true},
		{"Sell signal is not buy", SignalTypeSell, false},
		{"Hold signal is not buy", SignalTypeHold, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalType.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalType_IsSell(t *testing.T) {
	tests := []struct {
		name     string
		signalType SignalType
		expected bool
	}{
		{"Buy signal is not sell", SignalTypeBuy, false},
		{"Sell signal is sell", SignalTypeSell, true},
		{"Hold signal is not sell", SignalTypeHold, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalType.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalType_IsHold(t *testing.T) {
	tests := []struct {
		name     string
		signalType SignalType
		expected bool
	}{
		{"Buy signal is not hold", SignalTypeBuy, false},
		{"Sell signal is not hold", SignalTypeSell, false},
		{"Hold signal is hold", SignalTypeHold, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalType.IsHold()
			if result != tt.expected {
				t.Errorf("IsHold() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalType_String(t *testing.T) {
	tests := []struct {
		name     string
		signalType SignalType
		expected string
	}{
		{"Buy signal string", SignalTypeBuy, "Buy"},
		{"Sell signal string", SignalTypeSell, "Sell"},
		{"Hold signal string", SignalTypeHold, "Hold"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalType.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalType_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid SignalType")
		}
	}()

	invalidSignalType := SignalType(999)
	_ = invalidSignalType.String()
}
