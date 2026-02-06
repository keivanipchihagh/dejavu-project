package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models/order"
)

func TestOrderStatus_String(t *testing.T) {
	tests := []struct {
		name        string
		orderStatus order.OrderStatus
		expected    string
	}{
		{
			name:        "pending order",
			orderStatus: order.OrderStatusPending,
			expected:    "pending",
		},
		{
			name:        "filled order",
			orderStatus: order.OrderStatusFilled,
			expected:    "filled",
		},
		{
			name:        "cancelled order",
			orderStatus: order.OrderStatusCancelled,
			expected:    "cancelled",
		},
		{
			name:        "rejected order",
			orderStatus: order.OrderStatusRejected,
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
		orderStatus order.OrderStatus
		expected    bool
	}{
		{
			name:        "pending order",
			orderStatus: order.OrderStatusPending,
			expected:    true,
		},
		{
			name:        "filled order",
			orderStatus: order.OrderStatusFilled,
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
		orderStatus order.OrderStatus
		expected    bool
	}{
		{
			name:        "filled order",
			orderStatus: order.OrderStatusFilled,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: order.OrderStatusPending,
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
		orderStatus order.OrderStatus
		expected    bool
	}{
		{
			name:        "cancelled order",
			orderStatus: order.OrderStatusCancelled,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: order.OrderStatusPending,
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
		orderStatus order.OrderStatus
		expected    bool
	}{
		{
			name:        "rejected order",
			orderStatus: order.OrderStatusRejected,
			expected:    true,
		},
		{
			name:        "pending order",
			orderStatus: order.OrderStatusPending,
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
