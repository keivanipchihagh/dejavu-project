package models

import (
	"testing"
)

func TestOrderSide_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		orderSide OrderSide
		expected bool
	}{
		{"Buy side is buy", OrderSideBuy, true},
		{"Sell side is not buy", OrderSideSell, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_IsSell(t *testing.T) {
	tests := []struct {
		name     string
		orderSide OrderSide
		expected bool
	}{
		{"Buy side is not sell", OrderSideBuy, false},
		{"Sell side is sell", OrderSideSell, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_GetOpposite(t *testing.T) {
	tests := []struct {
		name     string
		orderSide OrderSide
		expected OrderSide
	}{
		{"Buy opposite is sell", OrderSideBuy, OrderSideSell},
		{"Sell opposite is buy", OrderSideSell, OrderSideBuy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.GetOpposite()
			if result != tt.expected {
				t.Errorf("GetOpposite() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_GetOpposite_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid OrderSide")
		}
	}()

	invalidOrderSide := OrderSide(999)
	_ = invalidOrderSide.GetOpposite()
}

func TestOrderSide_GetPositionSide(t *testing.T) {
	tests := []struct {
		name     string
		orderSide OrderSide
		expected PositionSide
	}{
		{"Buy order maps to long position", OrderSideBuy, PositionSideLong},
		{"Sell order maps to short position", OrderSideSell, PositionSideShort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.GetPositionSide()
			if result != tt.expected {
				t.Errorf("GetPositionSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_GetPositionSide_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid OrderSide")
		}
	}()

	invalidOrderSide := OrderSide(999)
	_ = invalidOrderSide.GetPositionSide()
}

func TestOrderSide_String(t *testing.T) {
	tests := []struct {
		name     string
		orderSide OrderSide
		expected string
	}{
		{"Buy side string", OrderSideBuy, "Buy"},
		{"Sell side string", OrderSideSell, "Sell"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid OrderSide")
		}
	}()

	invalidOrderSide := OrderSide(999)
	_ = invalidOrderSide.String()
}
