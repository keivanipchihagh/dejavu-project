package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
)

func TestNewMarketOrder(t *testing.T) {
	tests := []struct {
		name          string
		orderId       int32
		tradeId       int32
		side          models.OrderSide
		quantity      float64
		price         float64
		commissionPtc float64
		expectErr     bool
	}{
		{
			name:          "Valid buy market order",
			orderId:       1,
			tradeId:       1,
			side:          models.OrderSideBuy,
			quantity:      100.0,
			price:         50.25,
			commissionPtc: 0.01,
		},
		{
			name:          "Valid sell market order",
			orderId:       2,
			tradeId:       2,
			side:          models.OrderSideSell,
			quantity:      100.0,
			price:         50.25,
			commissionPtc: 0.01,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := models.NewMarketOrder(tt.orderId, tt.tradeId, tt.price, tt.quantity, tt.side, tt.commissionPtc, time.Now())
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
			if order.Id != tt.orderId {
				t.Errorf("Expected order Id %d, got %d", tt.orderId, order.Id)
			}
			if order.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, order.Side)
			}
			if order.Type != models.OrderTypeMarket {
				t.Errorf("Expected type to be OrderTypeMarket, got %v", order.Type)
			}
			if order.Status != models.OrderStatusFilled {
				t.Errorf("Expected status to be models.OrderStatusFilled, got %v", order.Status)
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
			if len(order.Trades) != 1 {
				t.Fatalf("Expected exactly one trade after fill, got %d", len(order.Trades))
			}
			if order.Trades[0].Id != tt.tradeId {
				t.Errorf("Expected trade Id %d, got %d", tt.tradeId, order.Trades[0].Id)
			}
		})
	}
}

func TestOrder_GetTotalValue(t *testing.T) {
	order := &models.Order{
		Id:        1,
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
			err := tt.order.Cancel(time.Now())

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
			err := tt.order.Reject(time.Now())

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
				Id:       42,
				Side:     models.OrderSideBuy,
				Type:     models.OrderTypeMarket,
				Status:   models.OrderStatusPending,
				Quantity: 100.0,
				Price:    50.25,
			},
			expected: "Order{Id: 42, Side: buy, Type: market, Status: pending, Quantity: 100, Price: 50.25}",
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
