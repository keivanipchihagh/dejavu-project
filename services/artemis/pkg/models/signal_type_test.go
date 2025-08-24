package models

import (
	"testing"
)

func TestSignalSide_IsBuy(t *testing.T) {
	tests := []struct {
		name       string
		signalSide SignalSide
		expected   bool
	}{
		{"Buy signal is buy", SignalSideBuy, true},
		{"Sell signal is not buy", SignalSideSell, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalSide.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalSide_IsSell(t *testing.T) {
	tests := []struct {
		name       string
		signalSide SignalSide
		expected   bool
	}{
		{"Buy signal is not sell", SignalSideBuy, false},
		{"Sell signal is sell", SignalSideSell, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalSide.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalSide_String(t *testing.T) {
	tests := []struct {
		name       string
		signalSide SignalSide
		expected   string
	}{
		{"Buy signal string", SignalSideBuy, "Buy"},
		{"Sell signal string", SignalSideSell, "Sell"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signalSide.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignalSide_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid SignalSide")
		}
	}()

	invalidSignalSide := SignalSide(999)
	_ = invalidSignalSide.String()
}
