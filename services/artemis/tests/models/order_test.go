package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

func TestNewMarketOrder(t *testing.T) {
	tests := []struct {
		name          string
		side          models.OrderSide
		quantity      float64
		price         float64
		commissionPtc float64
		expectErr     bool
	}{
		{
			name:          "Valid buy market order",
			side:          models.OrderSideBuy,
			quantity:      100.0,
			price:         50.25,
			commissionPtc: 0.01,
			expectErr:     false,
		},
		{
			name:          "Valid sell market order",
			side:          models.OrderSideSell,
			quantity:      100.0,
			price:         50.25,
			commissionPtc: 0.01,
			expectErr:     false,
		},
		{
			name:          "Invalid quantity (zero)",
			side:          models.OrderSideBuy,
			quantity:      0.0,
			price:         50.25,
			commissionPtc: 0.01,
			expectErr:     true,
		},
		{
			name:          "Invalid quantity (negative)",
			side:          models.OrderSideBuy,
			quantity:      -100.0,
			price:         50.25,
			commissionPtc: 0.01,
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, trade, err := models.NewMarketOrder(tt.price, tt.quantity, tt.side, tt.commissionPtc, time.Now())
			if tt.expectErr {
				if err == nil {
					t.Error("Expected error, got none")
				}
				return
			}
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
				return
			}
			if trade == nil {
				t.Error("Expected trade to be set")
			}
			if order.Id == uuid.Nil {
				t.Error("Expected order ID to be set")
			}
			if order.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, order.Side)
			}
			if order.Type != models.OrderTypeMarket {
				t.Errorf("Expected type to be OrderTypeMarket, got %v", order.Type)
			}
			if order.Status != models.OrderStatusFilled {
				t.Errorf("Expected status to be models.OrderStatusPending, got %v", order.Status)
			}
			if order.Quantity != tt.quantity {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, order.Quantity)
			}
			if order.Price != tt.price {
				t.Errorf("Expected price to be %v, got %v", tt.price, order.Price)
			}
			if order.CommissionPtc != tt.commissionPtc {
				t.Errorf("Expected commission PTC to be %v, got %v", tt.commissionPtc, order.CommissionPtc)
			}
		})
	}
}

func TestOrder_GetTotalValue(t *testing.T) {
	order := &models.Order{
		Id:        uuid.New(),
		Side:      models.OrderSideBuy,
		Type:      models.OrderTypeMarket,
		CreatedAt: time.Now(),
		Quantity:  100.0,
		Price:     50.25,
	}

	expected := 100.0 * 50.25
	result := order.GetTotalValue()

	if result != expected {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestOrder_Cancel(t *testing.T) {
	tests := []struct {
		name      string
		order     *models.Order
		expectErr bool
	}{
		{
			name: "Cancel pending order",
			order: &models.Order{
				Status: models.OrderStatusPending,
			},
			expectErr: false,
		},
		{
			name: "Cancel filled order",
			order: &models.Order{
				Status: models.OrderStatusFilled,
			},
			expectErr: true,
		},
		{
			name: "Cancel cancelled order",
			order: &models.Order{
				Status: models.OrderStatusCancelled,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Cancel("test reason", time.Now())

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Expected no error, got %v", err)
				return
			}

			if !tt.order.Status.IsCancelled() {
				t.Errorf("Expected status to be models.OrderStatusCancelled, got %v", tt.order.Status)
			}
		})
	}
}

func TestOrder_Reject(t *testing.T) {
	tests := []struct {
		name      string
		order     *models.Order
		expectErr bool
	}{
		{
			name: "Reject pending order",
			order: &models.Order{
				Status: models.OrderStatusPending,
			},
			expectErr: false,
		},
		{
			name: "Reject filled order",
			order: &models.Order{
				Status: models.OrderStatusFilled,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Reject("test reason", time.Now())

			if tt.expectErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Expected no error, got %v", err)
				return
			}

			if !tt.order.Status.IsRejected() {
				t.Errorf("Expected status to be models.OrderStatusRejected, got %v", tt.order.Status)
			}
		})
	}
}

func TestOrder_GetFilledAt(t *testing.T) {
	now := time.Now()
	order := &models.Order{
		FilledAt: &now,
	}

	result := order.FilledAt
	if !result.Equal(now) {
		t.Errorf("GetFilledAt() = %v, want %v", result, now)
	}
}
func TestOrder_String(t *testing.T) {
	tests := []struct {
		name     string
		order    *models.Order
		expected string
	}{
		{
			name: "Order with all fields",
			order: &models.Order{
				Id:       uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
				Side:     models.OrderSideBuy,
				Type:     models.OrderTypeMarket,
				Status:   models.OrderStatusPending,
				Quantity: 100.0,
				Price:    50.25,
			},
			expected: "Order{Id: 123e4567-e89b-12d3-a456-426614174000, Side: buy, Type: market, Status: pending, Quantity: 100, Price: 50.25}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}
