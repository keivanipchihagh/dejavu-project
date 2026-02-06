package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/google/uuid"
)

func TestNewSignal(t *testing.T) {
	createdAt := time.Now()

	signal, err := models.NewSignal(order.OrderSideBuy, createdAt)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if signal.Id == uuid.Nil {
		t.Error("Expected signal ID to be set automatically")
	}
	if signal.Side != order.OrderSideBuy {
		t.Errorf("Expected signal type to be OrderSideBuy, got %v", signal.Side)
	}
	if signal.CreatedAt != createdAt {
		t.Errorf("Expected timestamp to be %v, got %v", createdAt, signal.CreatedAt)
	}
}
