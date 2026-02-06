package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/dejavu-project/services/artemis/pkg/models/position"
)

func TestPositionSide_String(t *testing.T) {
	tests := []struct {
		name         string
		positionSide position.PositionSide
		expected     string
	}{
		{
			name:         "long position",
			positionSide: position.PositionSideLong,
			expected:     "long",
		},
		{
			name:         "short position",
			positionSide: position.PositionSideShort,
			expected:     "short",
		},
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

func TestPositionSide_Opposite(t *testing.T) {
	tests := []struct {
		name         string
		positionSide position.PositionSide
		expected     position.PositionSide
	}{
		{
			name:         "long position",
			positionSide: position.PositionSideLong,
			expected:     position.PositionSideShort,
		},
		{
			name:         "short position",
			positionSide: position.PositionSideShort,
			expected:     position.PositionSideLong,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.Opposite()
			if result != tt.expected {
				t.Errorf("Opposite() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionSide_IsLong(t *testing.T) {
	tests := []struct {
		name         string
		positionSide position.PositionSide
		expected     bool
	}{
		{
			name:         "long position",
			positionSide: position.PositionSideLong,
			expected:     true,
		},
		{
			name:         "short position",
			positionSide: position.PositionSideShort,
			expected:     false,
		},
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
		positionSide position.PositionSide
		expected     bool
	}{
		{
			name:         "long position",
			positionSide: position.PositionSideLong,
			expected:     false,
		},
		{
			name:         "short position",
			positionSide: position.PositionSideShort,
			expected:     true,
		},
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

func TestPositionSide_OppositeOrderSide(t *testing.T) {
	tests := []struct {
		name         string
		positionSide position.PositionSide
		expected     order.OrderSide
	}{
		{
			name:         "long position",
			positionSide: position.PositionSideLong,
			expected:     order.OrderSideSell,
		},
		{
			name:         "short position",
			positionSide: position.PositionSideShort,
			expected:     order.OrderSideBuy,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionSide.OppositeOrderSide()
			if result != tt.expected {
				t.Errorf("OppositeOrderSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}
