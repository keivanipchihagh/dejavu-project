package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

func TestNewSignal(t *testing.T) {
	timestamp := time.Now()

	signal, err := models.NewSignal(100.0, models.OrderSideBuy, timestamp)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if signal.Id == uuid.Nil {
		t.Error("Expected signal ID to be set automatically")
	}
	if signal.Side != models.OrderSideBuy {
		t.Errorf("Expected signal type to be OrderSideBuy, got %v", signal.Side)
	}
	if signal.Timestamp != timestamp {
		t.Errorf("Expected timestamp to be %v, got %v", timestamp, signal.Timestamp)
	}
}
