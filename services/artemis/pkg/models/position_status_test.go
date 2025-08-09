package models

import (
	"testing"
)

func TestPositionStatus_IsOpen(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus PositionStatus
		expected       bool
	}{
		{"Open status is open", PositionStatusOpen, true},
		{"Closed status is not open", PositionStatusClosed, false},
		{"PartiallyClosed status is not open", PositionStatusPartiallyClosed, false},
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
		positionStatus PositionStatus
		expected       bool
	}{
		{"Open status is not closed", PositionStatusOpen, false},
		{"Closed status is closed", PositionStatusClosed, true},
		{"PartiallyClosed status is not closed", PositionStatusPartiallyClosed, false},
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

func TestPositionStatus_IsPartiallyClosed(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus PositionStatus
		expected       bool
	}{
		{"Open status is not partially closed", PositionStatusOpen, false},
		{"Closed status is not partially closed", PositionStatusClosed, false},
		{"PartiallyClosed status is partially closed", PositionStatusPartiallyClosed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.IsPartiallyClosed()
			if result != tt.expected {
				t.Errorf("IsPartiallyClosed() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionStatus_IsActive(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus PositionStatus
		expected       bool
	}{
		{"Open status is active", PositionStatusOpen, true},
		{"Closed status is not active", PositionStatusClosed, false},
		{"PartiallyClosed status is active", PositionStatusPartiallyClosed, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.IsActive()
			if result != tt.expected {
				t.Errorf("IsActive() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionStatus_IsFinal(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus PositionStatus
		expected       bool
	}{
		{"Open status is not final", PositionStatusOpen, false},
		{"Closed status is final", PositionStatusClosed, true},
		{"PartiallyClosed status is not final", PositionStatusPartiallyClosed, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.positionStatus.IsFinal()
			if result != tt.expected {
				t.Errorf("IsFinal() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPositionStatus_String(t *testing.T) {
	tests := []struct {
		name           string
		positionStatus PositionStatus
		expected       string
	}{
		{"Open status string", PositionStatusOpen, "Open"},
		{"Closed status string", PositionStatusClosed, "Closed"},
		{"PartiallyClosed status string", PositionStatusPartiallyClosed, "PartiallyClosed"},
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

func TestPositionStatus_String_Invalid(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("Expected panic for invalid PositionStatus")
		}
	}()

	invalidPositionStatus := PositionStatus(999)
	_ = invalidPositionStatus.String()
}
