package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

func TestPositionStatus_String(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus models.PositionStatus
		expected       string
	}{
		{
			name:           "open position",
			positionStatus: models.PositionStatusOpen,
			expected:       "open",
		},
		{
			name:           "closed position",
			positionStatus: models.PositionStatusClosed,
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
		positionStatus models.PositionStatus
		expected       bool
	}{
		{
			name:           "open position",
			positionStatus: models.PositionStatusOpen,
			expected:       true,
		},
		{
			name:           "closed position",
			positionStatus: models.PositionStatusClosed,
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
		positionStatus models.PositionStatus
		expected       bool
	}{
		{
			name:           "open position",
			positionStatus: models.PositionStatusOpen,
			expected:       false,
		},
		{
			name:           "closed position",
			positionStatus: models.PositionStatusClosed,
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
