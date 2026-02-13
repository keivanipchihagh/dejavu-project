package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

func TestOrderType_String(t *testing.T) {
	tests := []struct {
		name      string
		orderType models.OrderType
		expected  string
	}{
		{
			name:      "market order",
			orderType: models.OrderTypeMarket,
			expected:  "market",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderType_IsMarketOrder(t *testing.T) {
	tests := []struct {
		name      string
		orderType models.OrderType
		expected  bool
	}{
		{
			name:      "market order",
			orderType: models.OrderTypeMarket,
			expected:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.IsMarketOrder()
			if result != tt.expected {
				t.Errorf("IsMarketOrder() = %v, want %v", result, tt.expected)
			}
		})
	}
}
