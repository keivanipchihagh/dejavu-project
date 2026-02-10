package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models/order"
)

func TestOrderSide_String(t *testing.T) {
	tests := []struct {
		name      string
		orderSide order.OrderSide
		expected  string
	}{
		{
			name:      "buy order",
			orderSide: order.OrderSideBuy,
			expected:  "buy",
		},
		{
			name:      "sell order",
			orderSide: order.OrderSideSell,
			expected:  "sell",
		},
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

func TestOrderSide_Opposite(t *testing.T) {
	tests := []struct {
		name      string
		orderSide order.OrderSide
		expected  order.OrderSide
	}{
		{
			name:      "buy order",
			orderSide: order.OrderSideBuy,
			expected:  order.OrderSideSell,
		},
		{
			name:      "sell order",
			orderSide: order.OrderSideSell,
			expected:  order.OrderSideBuy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderSide.Opposite()
			if result != tt.expected {
				t.Errorf("Opposite() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderSide_IsBuy(t *testing.T) {
	tests := []struct {
		name      string
		orderSide order.OrderSide
		expected  bool
	}{
		{
			name:      "buy order",
			orderSide: order.OrderSideBuy,
			expected:  true,
		},
		{
			name:      "sell order",
			orderSide: order.OrderSideSell,
			expected:  false,
		},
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
		name      string
		orderSide order.OrderSide
		expected  bool
	}{
		{
			name:      "buy order",
			orderSide: order.OrderSideBuy,
			expected:  false,
		},
		{
			name:      "sell order",
			orderSide: order.OrderSideSell,
			expected:  true,
		},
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
