package models

import (
	"testing"
)

func TestPositionSide_IsLong(t *testing.T) {
	tests := []struct {
		name         string
		positionSide PositionSide
		expected     bool
	}{
		{"Long position is long", PositionSideLong, true},
		{"Short position is not long", PositionSideShort, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.IsLong()
			if result != tt.expected {
				t.Errorf("IsLong() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_IsShort(t *testing.T) {
	tests := []struct {
		name         string
		positionSide PositionSide
		expected     bool
	}{
		{"Long position is not short", PositionSideLong, false},
		{"Short position is short", PositionSideShort, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.IsShort()
			if result != tt.expected {
				t.Errorf("IsShort() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_GetOpposite(t *testing.T) {
	tests := []struct {
		name         string
		positionSide PositionSide
		expected     PositionSide
	}{
		{"Long opposite is short", PositionSideLong, PositionSideShort},
		{"Short opposite is long", PositionSideShort, PositionSideLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.GetOpposite()
			if result != tt.expected {
				t.Errorf("GetOpposite() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_GetOpposite_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid PositionSide")
		}
	}()

	invalidPositionSide := PositionSide(999)
	_ = invalidPositionSide.GetOpposite()
}

func TestPositionSide_GetOrderSide(t *testing.T) {
	tests := []struct {
		name         string
		positionSide PositionSide
		expected     OrderSide
	}{
		{"Long position maps to buy order", PositionSideLong, OrderSideBuy},
		{"Short position maps to sell order", PositionSideShort, OrderSideSell},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.GetOrderSide()
			if result != tt.expected {
				t.Errorf("GetOrderSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_GetOrderSide_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid PositionSide")
		}
	}()

	invalidPositionSide := PositionSide(999)
	_ = invalidPositionSide.GetOrderSide()
}

func TestPositionSide_String(t *testing.T) {
	tests := []struct {
		name         string
		positionSide PositionSide
		expected     string
	}{
		{"Long position string", PositionSideLong, "Long"},
		{"Short position string", PositionSideShort, "Short"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid PositionSide")
		}
	}()

	invalidPositionSide := PositionSide(999)
	_ = invalidPositionSide.String()
}
