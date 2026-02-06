package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models/position"
)

func TestPositionStatus_String(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus position.PositionStatus
		expected       string
	}{
		{
			name:           "open position",
			positionStatus: position.PositionStatusOpen,
			expected:       "open",
		},
		{
			name:           "closed position",
			positionStatus: position.PositionStatusClosed,
			expected:       "closed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionStatus_IsOpen(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus position.PositionStatus
		expected       bool
	}{
		{
			name:           "open position",
			positionStatus: position.PositionStatusOpen,
			expected:       true,
		},
		{
			name:           "closed position",
			positionStatus: position.PositionStatusClosed,
			expected:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.IsOpen()
			if result != tt.expected {
				t.Errorf("IsOpen() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionStatus_IsClosed(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus position.PositionStatus
		expected       bool
	}{
		{
			name:           "open position",
			positionStatus: position.PositionStatusOpen,
			expected:       false,
		},
		{
			name:           "closed position",
			positionStatus: position.PositionStatusClosed,
			expected:       true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.IsClosed()
			if result != tt.expected {
				t.Errorf("IsClosed() = %v, want %v", result, tt.expected)
			}
		})
	}
}
