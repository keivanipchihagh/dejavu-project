package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

func TestNewSignal(t *testing.T) {
	createdAt := time.Now()

	signal, err := models.NewSignal(models.OrderSideBuy, createdAt)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if signal.Id == uuid.Nil {
		t.Error("Expected signal ID to be set automatically")
	}
	if signal.Side != models.OrderSideBuy {
		t.Errorf("Expected signal type to be OrderSideBuy, got %v", signal.Side)
	}
	if signal.CreatedAt != createdAt {
		t.Errorf("Expected timestamp to be %v, got %v", createdAt, signal.CreatedAt)
	}
}

func TestSignal_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		signal   *models.Signal
		expected bool
	}{
		{
			name:     "Buy signal is buy",
			signal:   &models.Signal{Side: models.OrderSideBuy},
			expected: true,
		},
		{
			name:     "Sell signal is not buy",
			signal:   &models.Signal{Side: models.OrderSideSell},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignal_IsSell(t *testing.T) {
	tests := []struct {
		name     string
		signal   *models.Signal
		expected bool
	}{
		{
			name:     "Buy order signal is not sell",
			signal:   &models.Signal{Side: models.OrderSideBuy},
			expected: false,
		},
		{
			name:     "Sell order signal is sell",
			signal:   &models.Signal{Side: models.OrderSideSell},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}
