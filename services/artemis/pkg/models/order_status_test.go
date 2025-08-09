package models

import (
	"testing"
)

func TestOrderStatus_IsPending(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is pending", OrderStatusPending, true},
		{"Filled status is not pending", OrderStatusFilled, false},
		{"Cancelled status is not pending", OrderStatusCancelled, false},
		{"PartiallyFilled status is not pending", OrderStatusPartiallyFilled, false},
		{"Rejected status is not pending", OrderStatusRejected, false},
		{"Expired status is not pending", OrderStatusExpired, false},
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
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not filled", OrderStatusPending, false},
		{"Filled status is filled", OrderStatusFilled, true},
		{"Cancelled status is not filled", OrderStatusCancelled, false},
		{"PartiallyFilled status is not filled", OrderStatusPartiallyFilled, false},
		{"Rejected status is not filled", OrderStatusRejected, false},
		{"Expired status is not filled", OrderStatusExpired, false},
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
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not cancelled", OrderStatusPending, false},
		{"Filled status is not cancelled", OrderStatusFilled, false},
		{"Cancelled status is cancelled", OrderStatusCancelled, true},
		{"PartiallyFilled status is not cancelled", OrderStatusPartiallyFilled, false},
		{"Rejected status is not cancelled", OrderStatusRejected, false},
		{"Expired status is not cancelled", OrderStatusExpired, false},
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

func TestOrderStatus_IsPartiallyFilled(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not partially filled", OrderStatusPending, false},
		{"Filled status is not partially filled", OrderStatusFilled, false},
		{"Cancelled status is not partially filled", OrderStatusCancelled, false},
		{"PartiallyFilled status is partially filled", OrderStatusPartiallyFilled, true},
		{"Rejected status is not partially filled", OrderStatusRejected, false},
		{"Expired status is not partially filled", OrderStatusExpired, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsPartiallyFilled()
			if result != tt.expected {
				t.Errorf("IsPartiallyFilled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsRejected(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not rejected", OrderStatusPending, false},
		{"Filled status is not rejected", OrderStatusFilled, false},
		{"Cancelled status is not rejected", OrderStatusCancelled, false},
		{"PartiallyFilled status is not rejected", OrderStatusPartiallyFilled, false},
		{"Rejected status is rejected", OrderStatusRejected, true},
		{"Expired status is not rejected", OrderStatusExpired, false},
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

func TestOrderStatus_IsExpired(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not expired", OrderStatusPending, false},
		{"Filled status is not expired", OrderStatusFilled, false},
		{"Cancelled status is not expired", OrderStatusCancelled, false},
		{"PartiallyFilled status is not expired", OrderStatusPartiallyFilled, false},
		{"Rejected status is not expired", OrderStatusRejected, false},
		{"Expired status is expired", OrderStatusExpired, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsExpired()
			if result != tt.expected {
				t.Errorf("IsExpired() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsActive(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is active", OrderStatusPending, true},
		{"Filled status is not active", OrderStatusFilled, false},
		{"Cancelled status is not active", OrderStatusCancelled, false},
		{"PartiallyFilled status is active", OrderStatusPartiallyFilled, true},
		{"Rejected status is not active", OrderStatusRejected, false},
		{"Expired status is not active", OrderStatusExpired, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsActive()
			if result != tt.expected {
				t.Errorf("IsActive() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsFinal(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not final", OrderStatusPending, false},
		{"Filled status is final", OrderStatusFilled, true},
		{"Cancelled status is final", OrderStatusCancelled, true},
		{"PartiallyFilled status is not final", OrderStatusPartiallyFilled, false},
		{"Rejected status is final", OrderStatusRejected, true},
		{"Expired status is final", OrderStatusExpired, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsFinal()
			if result != tt.expected {
				t.Errorf("IsFinal() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_IsExecuted(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   bool
	}{
		{"Pending status is not executed", OrderStatusPending, false},
		{"Filled status is executed", OrderStatusFilled, true},
		{"Cancelled status is not executed", OrderStatusCancelled, false},
		{"PartiallyFilled status is executed", OrderStatusPartiallyFilled, true},
		{"Rejected status is not executed", OrderStatusRejected, false},
		{"Expired status is not executed", OrderStatusExpired, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderStatus.IsExecuted()
			if result != tt.expected {
				t.Errorf("IsExecuted() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderStatus_String(t *testing.T) {
	tests := []struct {
		name       string
		orderStatus OrderStatus
		expected   string
	}{
		{"Pending status string", OrderStatusPending, "Pending"},
		{"Filled status string", OrderStatusFilled, "Filled"},
		{"Cancelled status string", OrderStatusCancelled, "Cancelled"},
		{"PartiallyFilled status string", OrderStatusPartiallyFilled, "PartiallyFilled"},
		{"Rejected status string", OrderStatusRejected, "Rejected"},
		{"Expired status string", OrderStatusExpired, "Expired"},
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

func TestOrderStatus_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid OrderStatus")
		}
	}()

	invalidOrderStatus := OrderStatus(999)
	_ = invalidOrderStatus.String()
}
