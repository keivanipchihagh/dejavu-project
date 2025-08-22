package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewMarketOrder(t *testing.T) {
	tests := []struct {
		name      string
		side      OrderSide
		quantity  decimal.Decimal
		expectErr bool
	}{
		{
			name:      "Valid buy market order",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(100.0),
			expectErr: false,
		},
		{
			name:      "Valid sell market order",
			side:      OrderSideSell,
			quantity:  decimal.NewFromFloat(100.0),
			expectErr: false,
		},
		{
			name:      "Invalid quantity (zero)",
			side:      OrderSideBuy,
			quantity:  decimal.Zero,
			expectErr: true,
		},
		{
			name:      "Invalid quantity (negative)",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(-100.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := NewMarketOrder(tt.side, tt.quantity)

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
			if !order.FilledQuantity.Equal(decimal.Zero) {
				t.Errorf("Expected filled quantity to be 0, got %v", order.FilledQuantity)
			}
			if !order.RemainingQuantity.Equal(tt.quantity) {
				t.Errorf("Expected remaining quantity to be %v, got %v", tt.quantity, order.RemainingQuantity)
			}
		})
	}
}

func TestNewLimitOrder(t *testing.T) {
	tests := []struct {
		name      string
		side      OrderSide
		quantity  decimal.Decimal
		price     decimal.Decimal
		expectErr bool
	}{
		{
			name:      "Valid buy limit order",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(100.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: false,
		},
		{
			name:      "Valid sell limit order",
			side:      OrderSideSell,
			quantity:  decimal.NewFromFloat(100.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: false,
		},
		{
			name:      "Invalid quantity (zero)",
			side:      OrderSideBuy,
			quantity:  decimal.Zero,
			price:     decimal.NewFromFloat(50.25),
			expectErr: true,
		},
		{
			name:      "Invalid price (zero)",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(100.0),
			price:     decimal.Zero,
			expectErr: true,
		},
		{
			name:      "Invalid price (negative)",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(100.0),
			price:     decimal.NewFromFloat(-50.25),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := NewLimitOrder(tt.side, tt.quantity, tt.price)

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
			if order.Type != OrderTypeLimit {
				t.Errorf("Expected type to be OrderTypeLimit, got %v", order.Type)
			}
			if order.Status != OrderStatusPending {
				t.Errorf("Expected status to be OrderStatusPending, got %v", order.Status)
			}
			if !order.Quantity.Equal(tt.quantity) {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, order.Quantity)
			}
			if !order.Price.Equal(tt.price) {
				t.Errorf("Expected price to be %v, got %v", tt.price, order.Price)
			}
		})
	}
}

func TestNewStopOrder(t *testing.T) {
	tests := []struct {
		name      string
		side      OrderSide
		quantity  decimal.Decimal
		stopPrice decimal.Decimal
		expectErr bool
	}{
		{
			name:      "Valid buy stop order",
			side:      OrderSideBuy,
			quantity:  decimal.NewFromFloat(100.0),
			stopPrice: decimal.NewFromFloat(55.0),
			expectErr: false,
		},
		{
			name:      "Valid sell stop order",
			side:      OrderSideSell,
			quantity:  decimal.NewFromFloat(100.0),
			stopPrice: decimal.NewFromFloat(45.0),
			expectErr: false,
		},
		{
			name:      "Invalid quantity (zero)",
			side:      OrderSideBuy,
			quantity:  decimal.Zero,
			stopPrice: decimal.NewFromFloat(55.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := NewStopOrder(tt.side, tt.quantity, tt.stopPrice)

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
			if order.Type != OrderTypeStop {
				t.Errorf("Expected type to be OrderTypeStop, got %v", order.Type)
			}
			if !order.StopPrice.Equal(tt.stopPrice) {
				t.Errorf("Expected stop price to be %v, got %v", tt.stopPrice, order.StopPrice)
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
				Status:         OrderStatusFilled,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(100.0),
			},
			expected: true,
		},
		{
			name: "Partially filled order",
			order: &Order{
				Status:         OrderStatusPartiallyFilled,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(50.0),
			},
			expected: false,
		},
		{
			name: "Pending order",
			order: &Order{
				Status:         OrderStatusPending,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.Zero,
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

func TestOrder_IsPartiallyFilled(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name: "Partially filled order",
			order: &Order{
				Status:         OrderStatusPartiallyFilled,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(50.0),
			},
			expected: true,
		},
		{
			name: "Filled order",
			order: &Order{
				Status:         OrderStatusFilled,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(100.0),
			},
			expected: false,
		},
		{
			name: "Pending order with some fills",
			order: &Order{
				Status:         OrderStatusPending,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(50.0),
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.IsPartiallyFilled()
			if result != tt.expected {
				t.Errorf("IsPartiallyFilled() = %v, want %v", result, tt.expected)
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

func TestOrder_GetFillPercentage(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected decimal.Decimal
	}{
		{
			name: "Fully filled order",
			order: &Order{
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(100.0),
			},
			expected: decimal.NewFromFloat(100.0),
		},
		{
			name: "Half filled order",
			order: &Order{
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(50.0),
			},
			expected: decimal.NewFromFloat(50.0),
		},
		{
			name: "Empty order",
			order: &Order{
				Quantity:       decimal.Zero,
				FilledQuantity: decimal.Zero,
			},
			expected: decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.GetFillPercentage()
			if !result.Equal(tt.expected) {
				t.Errorf("GetFillPercentage() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_UpdateStatus(t *testing.T) {
	order := &Order{
		Status:    OrderStatusPending,
		UpdatedAt: time.Now().Add(-time.Hour),
	}

	oldUpdatedAt := order.UpdatedAt
	order.UpdateStatus(OrderStatusFilled)

	if order.Status != OrderStatusFilled {
		t.Errorf("Expected status to be OrderStatusFilled, got %v", order.Status)
	}
	if !order.UpdatedAt.After(oldUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestOrder_Fill(t *testing.T) {
	tests := []struct {
		name      string
		order     *Order
		quantity  decimal.Decimal
		price     decimal.Decimal
		expectErr bool
	}{
		{
			name: "Valid fill",
			order: &Order{
				Status:         OrderStatusPending,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.Zero,
				Type:           OrderTypeMarket,
			},
			quantity:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: false,
		},
		{
			name: "Invalid quantity (zero)",
			order: &Order{
				Status: OrderStatusPending,
			},
			quantity:  decimal.Zero,
			price:     decimal.NewFromFloat(50.25),
			expectErr: true,
		},
		{
			name: "Invalid quantity (negative)",
			order: &Order{
				Status: OrderStatusPending,
			},
			quantity:  decimal.NewFromFloat(-50.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: true,
		},
		{
			name: "Fill exceeds quantity",
			order: &Order{
				Status:         OrderStatusPending,
				Quantity:       decimal.NewFromFloat(100.0),
				FilledQuantity: decimal.NewFromFloat(80.0),
			},
			quantity:  decimal.NewFromFloat(30.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: true,
		},
		{
			name: "Inactive order",
			order: &Order{
				Status: OrderStatusFilled,
			},
			quantity:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(50.25),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.order.Fill(tt.quantity, tt.price)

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

			expectedFilled := decimal.NewFromFloat(50.0) // The test starts with FilledQuantity = 0 and fills 50
			if !tt.order.FilledQuantity.Equal(expectedFilled) {
				t.Errorf("Expected filled quantity to be %v, got %v", expectedFilled, tt.order.FilledQuantity)
			}

			expectedRemaining := tt.order.Quantity.Sub(tt.order.FilledQuantity)
			if !tt.order.RemainingQuantity.Equal(expectedRemaining) {
				t.Errorf("Expected remaining quantity to be %v, got %v", expectedRemaining, tt.order.RemainingQuantity)
			}
		})
	}
}

func TestOrder_GetTotalValue(t *testing.T) {
	order := &Order{
		Quantity: decimal.NewFromFloat(100.0),
		Price:    decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := order.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestOrder_GetFilledValue(t *testing.T) {
	order := &Order{
		Quantity:       decimal.NewFromFloat(100.0),
		Price:          decimal.NewFromFloat(50.25),
		FilledQuantity: decimal.NewFromFloat(60.0),
	}

	expected := decimal.NewFromFloat(60.0).Mul(decimal.NewFromFloat(50.25))
	result := order.GetFilledValue()

	if !result.Equal(expected) {
		t.Errorf("GetFilledValue() = %v, want %v", result, expected)
	}
}

func TestOrder_GetRemainingValue(t *testing.T) {
	order := &Order{
		Quantity:          decimal.NewFromFloat(100.0),
		Price:             decimal.NewFromFloat(50.25),
		RemainingQuantity: decimal.NewFromFloat(40.0),
	}

	expected := decimal.NewFromFloat(40.0).Mul(decimal.NewFromFloat(50.25))
	result := order.GetRemainingValue()

	if !result.Equal(expected) {
		t.Errorf("GetRemainingValue() = %v, want %v", result, expected)
	}
}

func TestOrder_CreateTrade(t *testing.T) {
	order := &Order{
		Id:   uuid.New(),
		Side: OrderSideBuy,
		Type: OrderTypeMarket,
	}

	trade, err := order.CreateTrade(decimal.NewFromFloat(50.0), decimal.NewFromFloat(50.25), decimal.NewFromFloat(2.50))

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
		return
	}

	if trade.OrderId != order.Id {
		t.Errorf("Expected order ID to be %v, got %v", order.Id, trade.OrderId)
	}
	if trade.Side != order.Side {
		t.Errorf("Expected side to be %v, got %v", order.Side, trade.Side)
	}
	if trade.Type != order.Type {
		t.Errorf("Expected type to be %v, got %v", order.Type, trade.Type)
	}
}

func TestOrder_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name:     "Buy order",
			order:    &Order{Side: OrderSideBuy},
			expected: true,
		},
		{
			name:     "Sell order",
			order:    &Order{Side: OrderSideSell},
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
			name:     "Buy order",
			order:    &Order{Side: OrderSideBuy},
			expected: false,
		},
		{
			name:     "Sell order",
			order:    &Order{Side: OrderSideSell},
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

func TestOrder_String(t *testing.T) {
	order := &Order{
		Id:       uuid.New(),
		Side:     OrderSideBuy,
		Type:     OrderTypeMarket,
		Status:   OrderStatusPending,
		Quantity: decimal.NewFromFloat(100.0),
		Price:    decimal.NewFromFloat(50.25),
	}

	expected := "Order{ID: order_123, Side: Buy, Type: Market, Status: Pending, Quantity: 100, Price: 50.25}"
	result := order.String()

	if result != expected {
		t.Errorf("String() = %v, want %v", result, expected)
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
			result := tt.order.IsExpiredAt(tt.checkAt)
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
			name: "Cancel partially filled order",
			order: &Order{
				Status: OrderStatusPartiallyFilled,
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

			if tt.order.Status != OrderStatusCancelled {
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

			if tt.order.Status != OrderStatusRejected {
				t.Errorf("Expected status to be OrderStatusRejected, got %v", tt.order.Status)
			}
		})
	}
}

func TestOrder_SetStopLoss(t *testing.T) {
	order := &Order{}

	// Test valid stop loss
	err := order.SetStopLoss(decimal.NewFromFloat(90.0))
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if order.StopLoss == nil || !order.StopLoss.Equal(decimal.NewFromFloat(90.0)) {
		t.Errorf("Expected stop loss to be set to 90.0, got %v", order.StopLoss)
	}

	// Test invalid stop loss (negative)
	err = order.SetStopLoss(decimal.NewFromFloat(-10.0))
	if err == nil {
		t.Error("Expected error for negative stop loss")
	}
}

func TestOrder_SetTakeProfit(t *testing.T) {
	order := &Order{}

	// Test valid take profit
	err := order.SetTakeProfit(decimal.NewFromFloat(110.0))
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if order.TakeProfit == nil || !order.TakeProfit.Equal(decimal.NewFromFloat(110.0)) {
		t.Errorf("Expected take profit to be set to 110.0, got %v", order.TakeProfit)
	}

	// Test invalid take profit (negative)
	err = order.SetTakeProfit(decimal.NewFromFloat(-10.0))
	if err == nil {
		t.Error("Expected error for negative take profit")
	}
}

func TestOrder_HasStopLoss(t *testing.T) {
	stopLoss := decimal.NewFromFloat(90.0)
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name:     "Order with stop loss",
			order:    &Order{StopLoss: &stopLoss},
			expected: true,
		},
		{
			name:     "Order without stop loss",
			order:    &Order{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.HasStopLoss()
			if result != tt.expected {
				t.Errorf("HasStopLoss() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_HasTakeProfit(t *testing.T) {
	takeProfit := decimal.NewFromFloat(110.0)
	tests := []struct {
		name     string
		order    *Order
		expected bool
	}{
		{
			name:     "Order with take profit",
			order:    &Order{TakeProfit: &takeProfit},
			expected: true,
		},
		{
			name:     "Order without take profit",
			order:    &Order{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.HasTakeProfit()
			if result != tt.expected {
				t.Errorf("HasTakeProfit() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_GetStopLoss(t *testing.T) {
	stopLoss := decimal.NewFromFloat(90.0)
	tests := []struct {
		name     string
		order    *Order
		expected *decimal.Decimal
	}{
		{
			name:     "Order with stop loss",
			order:    &Order{StopLoss: &stopLoss},
			expected: &stopLoss,
		},
		{
			name:     "Order without stop loss",
			order:    &Order{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.GetStopLoss()
			if result != tt.expected {
				t.Errorf("GetStopLoss() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestOrder_GetTakeProfit(t *testing.T) {
	takeProfit := decimal.NewFromFloat(110.0)
	tests := []struct {
		name     string
		order    *Order
		expected *decimal.Decimal
	}{
		{
			name:     "Order with take profit",
			order:    &Order{TakeProfit: &takeProfit},
			expected: &takeProfit,
		},
		{
			name:     "Order without take profit",
			order:    &Order{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.order.GetTakeProfit()
			if result != tt.expected {
				t.Errorf("GetTakeProfit() = %v, want %v", result, tt.expected)
			}
		})
	}
}
