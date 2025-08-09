package models

import (
	"testing"
)

func TestOrderType_IsMarket(t *testing.T) {
	tests := []struct {
		name     string
		orderType OrderType
		expected bool
	}{
		{"Market order is market", OrderTypeMarket, true},
		{"Limit order is not market", OrderTypeLimit, false},
		{"Stop order is not market", OrderTypeStop, false},
		{"StopLimit order is not market", OrderTypeStopLimit, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.IsMarket()
			if result != tt.expected {
				t.Errorf("IsMarket() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderType_IsLimit(t *testing.T) {
	tests := []struct {
		name     string
		orderType OrderType
		expected bool
	}{
		{"Market order is not limit", OrderTypeMarket, false},
		{"Limit order is limit", OrderTypeLimit, true},
		{"Stop order is not limit", OrderTypeStop, false},
		{"StopLimit order is not limit", OrderTypeStopLimit, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.IsLimit()
			if result != tt.expected {
				t.Errorf("IsLimit() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderType_IsStop(t *testing.T) {
	tests := []struct {
		name     string
		orderType OrderType
		expected bool
	}{
		{"Market order is not stop", OrderTypeMarket, false},
		{"Limit order is not stop", OrderTypeLimit, false},
		{"Stop order is stop", OrderTypeStop, true},
		{"StopLimit order is not stop", OrderTypeStopLimit, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.IsStop()
			if result != tt.expected {
				t.Errorf("IsStop() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderType_IsStopLimit(t *testing.T) {
	tests := []struct {
		name     string
		orderType OrderType
		expected bool
	}{
		{"Market order is not stop limit", OrderTypeMarket, false},
		{"Limit order is not stop limit", OrderTypeLimit, false},
		{"Stop order is not stop limit", OrderTypeStop, false},
		{"StopLimit order is stop limit", OrderTypeStopLimit, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.orderType.IsStopLimit()
			if result != tt.expected {
				t.Errorf("IsStopLimit() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrderType_String(t *testing.T) {
	tests := []struct {
		name     string
		orderType OrderType
		expected string
	}{
		{"Market order string", OrderTypeMarket, "Market"},
		{"Limit order string", OrderTypeLimit, "Limit"},
		{"Stop order string", OrderTypeStop, "Stop"},
		{"StopLimit order string", OrderTypeStopLimit, "StopLimit"},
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

func TestOrderType_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid OrderType")
		}
	}()

	invalidOrderType := OrderType(999)
	_ = invalidOrderType.String()
}
