package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewMarketOrder(t *testing.T) {
	tests := []struct {
		name          string
		side          OrderSide
		quantity      decimal.Decimal
		price         decimal.Decimal
		commissionPtc decimal.Decimal
		expectErr     bool
	}{
		{
			name:          "Valid buy market order",
			side:          OrderSideBuy,
			quantity:      decimal.NewFromFloat(100.0),
			price:         decimal.NewFromFloat(50.25),
			commissionPtc: decimal.NewFromFloat(0.01),
			expectErr:     false,
		},
		{
			name:          "Valid sell market order",
			side:          OrderSideSell,
			quantity:      decimal.NewFromFloat(100.0),
			price:         decimal.NewFromFloat(50.25),
			commissionPtc: decimal.NewFromFloat(0.01),
			expectErr:     false,
		},
		{
			name:          "Invalid quantity (zero)",
			side:          OrderSideBuy,
			quantity:      decimal.Zero,
			price:         decimal.NewFromFloat(50.25),
			commissionPtc: decimal.NewFromFloat(0.01),
			expectErr:     true,
		},
		{
			name:          "Invalid quantity (negative)",
			side:          OrderSideBuy,
			quantity:      decimal.NewFromFloat(-100.0),
			price:         decimal.NewFromFloat(50.25),
			commissionPtc: decimal.NewFromFloat(0.01),
			expectErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, _, err := NewMarketOrder(tt.price, tt.quantity, tt.commissionPtc, tt.side, time.Now())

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

			if order.Id == uuid.Nil {
				t.Error("Expected order ID to be set")
			}
			if order.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, order.Side)
			}
			if order.Type != OrderTypeMarket {
				t.Errorf("Expected type to be OrderTypeMarket, got %v", order.Type)
			}
			if order.Status != OrderStatusPending {
				t.Errorf("Expected status to be OrderStatusPending, got %v", order.Status)
			}
			if !order.Quantity.Equal(tt.quantity) {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, order.Quantity)
			}
			if !order.Price.Equal(decimal.Zero) {
				t.Errorf("Expected price to be 0, got %v", order.Price)
			}
		})
	}
}

func TestOrder_IsFilled(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			expected: true,
		},
		{
			name: "Pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsFilled()
			if result != tt.expected {
				t.Errorf("IsFilled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsPending(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expected: true,
		},
		{
			name: "Filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			expected: false,
		},
		{
			name: "Cancelled order",
			order: &Order{
				Status: OrderStatusCancelled,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsPending()
			if result != tt.expected {
				t.Errorf("IsPending() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsCancelled(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Cancelled order",
			order: &Order{
				Status: OrderStatusCancelled,
			},
			expected: true,
		},
		{
			name: "Pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expected: false,
		},
		{
			name: "Filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsCancelled()
			if result != tt.expected {
				t.Errorf("IsCancelled() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsRejected(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Rejected order",
			order: &Order{
				Status: OrderStatusRejected,
			},
			expected: true,
		},
		{
			name: "Pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsRejected()
			if result != tt.expected {
				t.Errorf("IsRejected() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsExpired(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Expired order",
			order: &Order{
				Status: OrderStatusExpired,
			},
			expected: true,
		},
		{
			name: "Pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsExpired()
			if result != tt.expected {
				t.Errorf("IsExpired() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_GetTotalValue(t *testing.T) {
	order := &Order{
		Id:        uuid.New(),
		Side:      OrderSideBuy,
		Type:      OrderTypeMarket,
		CreatedAt: time.Now(),
		Quantity:  decimal.NewFromFloat(100.0),
		Price:     decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := order.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestOrder_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Buy order",
			order: &Order{
				Side: OrderSideBuy,
			},
			expected: true,
		},
		{
			name: "Sell order",
			order: &Order{
				Side: OrderSideSell,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsSell(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Buy order",
			order: &Order{
				Side: OrderSideBuy,
			},
			expected: false,
		},
		{
			name: "Sell order",
			order: &Order{
				Side: OrderSideSell,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_IsExpiredAt(t *testing.T) {
	now := time.Now()
	expiresAt := now.Add(time.Hour)

	tests := []struct {
		name     string
		order    *Order
		checkAt  time.Time
		expected bool
	}{
		{
			name: "Order with expiration in future",
			order: &Order{
				ExpiresAt: &expiresAt,
			},
			checkAt:  now,
			expected: false,
		},
		{
			name: "Order with expiration in past",
			order: &Order{
				ExpiresAt: &now,
			},
			checkAt:  expiresAt,
			expected: true,
		},
		{
			name: "Order without expiration",
			order: &Order{
				ExpiresAt: nil,
			},
			checkAt:  now,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsExpired()
			if result != tt.expected {
				t.Errorf("IsExpiredAt() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_Cancel(t *testing.T) {
	tests := []struct {
		name      string
		order     *Order
		expectErr bool
	}{
		{
			name: "Cancel pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expectErr: false,
		},
		{
			name: "Cancel filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			expectErr: true,
		},
		{
			name: "Cancel cancelled order",
			order: &Order{
				Status: OrderStatusCancelled,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Cancel("test reason")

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

			if !tt.order.IsCancelled() {
				t.Errorf("Expected status to be OrderStatusCancelled, got %v", tt.order.Status)
			}
		})
	}
}

func TestOrder_Reject(t *testing.T) {
	tests := []struct {
		name      string
		order     *Order
		expectErr bool
	}{
		{
			name: "Reject pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			expectErr: false,
		},
		{
			name: "Reject filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Reject("test reason")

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

			if !tt.order.IsRejected() {
				t.Errorf("Expected status to be OrderStatusRejected, got %v", tt.order.Status)
			}
		})
	}
}

func TestOrder_GetFilledAt(t *testing.T) {
	now := time.Now()
	order := &Order{
		FilledAt: &now,
	}

	result := order.FilledAt
	if !result.Equal(now) {
		t.Errorf("GetFilledAt() = %v, want %v", result, now)
	}
}

func TestOrder_Fill(t *testing.T) {
	tests := []struct {
		name      string
		order     *Order
		quantity  decimal.Decimal
		price     decimal.Decimal
		filledAt  time.Time
		expectErr bool
	}{
		{
			name: "Valid fill for pending order",
			order: &Order{
				Status: OrderStatusPending,
			},
			quantity:  decimal.NewFromFloat(100.0),
			price:     decimal.NewFromFloat(50.25),
			filledAt:  time.Now(),
			expectErr: false,
		},
		{
			name: "Invalid fill quantity (zero)",
			order: &Order{
				Status: OrderStatusPending,
			},
			quantity:  decimal.Zero,
			price:     decimal.NewFromFloat(50.25),
			filledAt:  time.Now(),
			expectErr: true,
		},
		{
			name: "Invalid fill quantity (negative)",
			order: &Order{
				Status: OrderStatusPending,
			},
			quantity:  decimal.NewFromFloat(-50.0),
			price:     decimal.NewFromFloat(50.25),
			filledAt:  time.Now(),
			expectErr: true,
		},
		{
			name: "Fill already filled order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			quantity:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(50.25),
			filledAt:  time.Now(),
			expectErr: true,
		},
		{
			name: "Fill cancelled order",
			order: &Order{
				Status: OrderStatusCancelled,
			},
			quantity:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(50.25),
			filledAt:  time.Now(),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade, _ := tt.order.Fill(tt.quantity, tt.price, decimal.NewFromFloat(2.50), tt.filledAt)

			if tt.expectErr {
				if trade == nil {
					t.Error("Expected trade to be set")
				}
				return
			}

			if trade == nil {
				t.Errorf("Expected trade to be set")
				return
			}

			if tt.order.Status != OrderStatusFilled {
				t.Errorf("Expected status to be OrderStatusFilled, got %v", tt.order.Status)
			}
			if !tt.order.FilledAt.Equal(tt.filledAt) {
				t.Errorf("Expected FilledAt to be %v, got %v", tt.filledAt, tt.order.FilledAt)
			}
			if trade.Id != tt.order.Id {
				t.Errorf("Expected trade ID to be %v, got %v", tt.order.Id, trade.Id)
			}
			if trade.Side != tt.order.Side {
				t.Errorf("Expected side to be %v, got %v", tt.order.Side, trade.Side)
			}
			if trade.CreatedAt.IsZero() {
				t.Error("Expected CreatedAt to be set")
			}
		})
	}
}

func TestOrder_String(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected string
	}{
		{
			name: "Order with all fields",
			order: &Order{
				Id:       uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
				Side:     OrderSideBuy,
				Type:     OrderTypeLimit,
				Status:   OrderStatusPending,
				Quantity: decimal.NewFromFloat(100.0),
				Price:    decimal.NewFromFloat(50.25),
			},
			expected: "Order{Id: 123e4567-e89b-12d3-a456-426614174000, Side: buy, Type: limit, Status: pending, Quantity: 100, Price: 50.25}",
		},
		{
			name: "Order without stop loss and take profit",
			order: &Order{
				Id:       uuid.MustParse("987fcdeb-51a2-43d7-8f9e-123456789abc"),
				Side:     OrderSideSell,
				Type:     OrderTypeMarket,
				Status:   OrderStatusFilled,
				Quantity: decimal.NewFromFloat(50.0),
				Price:    decimal.NewFromFloat(25.75),
			},
			expected: "Order{Id: 987fcdeb-51a2-43d7-8f9e-123456789abc, Side: sell, Type: market, Status: filled, Quantity: 50, Price: 25.75}",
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
