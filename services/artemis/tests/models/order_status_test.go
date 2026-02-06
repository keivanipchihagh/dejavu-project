package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

func TestOrderStatus_String(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus models.OrderStatus
		expected    string
	}{
		{
			name:        "pending order",
			orderStatus: models.OrderStatusPending,
			expected:    "pending",
		},
		{
			name:        "filled order",
			orderStatus: models.OrderStatusFilled,
			expected:    "filled",
		},
		{
			name:        "cancelled order",
			orderStatus: models.OrderStatusCancelled,
			expected:    "cancelled",
		},
		{
			name:        "rejected order",
			orderStatus: models.OrderStatusRejected,
			expected:    "rejected",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsPending(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus models.OrderStatus
		expected    bool
	}{
		{
			name:        "pending order",
			orderStatus: models.OrderStatusPending,
			expected:    true,
		},
		{
			name:        "filled order",
			orderStatus: models.OrderStatusFilled,
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsPending()
			if result != tt.expected {
				t.Errorf("IsPending() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsFilled(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus models.OrderStatus
		expected    bool
	}{
		{
			name:        "filled order",
			orderStatus: models.OrderStatusFilled,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: models.OrderStatusPending,
			expected:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsFilled()
			if result != tt.expected {
				t.Errorf("IsFilled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsCancelled(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus models.OrderStatus
		expected    bool
	}{
		{
			name:        "cancelled order",
			orderStatus: models.OrderStatusCancelled,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: models.OrderStatusPending,
			expected:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsCancelled()
			if result != tt.expected {
				t.Errorf("IsCancelled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsRejected(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus models.OrderStatus
		expected    bool
	}{
		{
			name:        "rejected order",
			orderStatus: models.OrderStatusRejected,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: models.OrderStatusPending,
			expected:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsRejected()
			if result != tt.expected {
				t.Errorf("IsRejected() = %v, want %v", result, tt.expected)
			}
		})
	}
}
