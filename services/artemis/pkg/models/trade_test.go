package models

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewTrade(t *testing.T) {
	tests := []struct {
		name       string
		side       OrderSide
		orderType  OrderType
		quantity   decimal.Decimal
		price      decimal.Decimal
		orderID    uuid.UUID
		commission decimal.Decimal
		expectErr  bool
	}{
		{
			name:       "Valid trade",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.Zero,
			price:      decimal.NewFromFloat(50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(-100.0),
			price:      decimal.NewFromFloat(50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
		{
			name:       "Invalid price (zero)",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.Zero,
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
		{
			name:       "Invalid price (negative)",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(-50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
		{
			name:       "Invalid commission (negative)",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(-2.50),
			expectErr:  true,
		},
		{
			name:       "Empty order ID",
			side:       OrderSideBuy,
			orderType:  OrderTypeMarket,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(50.25),
			orderID:    uuid.New(),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade, err := NewTrade(tt.side, tt.orderType, tt.quantity, tt.price, tt.orderID, tt.commission)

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

			if trade.ID == uuid.Nil {
				t.Error("Expected trade ID to be set")
			}
			if trade.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, trade.Side)
			}
			if trade.Type != tt.orderType {
				t.Errorf("Expected type to be %v, got %v", tt.orderType, trade.Type)
			}
			if !trade.Quantity.Equal(tt.quantity) {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, trade.Quantity)
			}
			if !trade.Price.Equal(tt.price) {
				t.Errorf("Expected price to be %v, got %v", tt.price, trade.Price)
			}
			if !trade.Commission.Equal(tt.commission) {
				t.Errorf("Expected commission to be %v, got %v", tt.commission, trade.Commission)
			}
			if trade.OrderID != tt.orderID {
				t.Errorf("Expected order ID to be %v, got %v", tt.orderID, trade.OrderID)
			}
			if trade.CreatedAt.IsZero() {
				t.Error("Expected CreatedAt to be set")
			}
			if trade.UpdatedAt.IsZero() {
				t.Error("Expected UpdatedAt to be set")
			}
		})
	}
}

func TestTrade_GetTotalValue(t *testing.T) {
	trade := &Trade{
		Quantity: decimal.NewFromFloat(100.0),
		Price:    decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := trade.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestTrade_GetNetValue(t *testing.T) {
	trade := &Trade{
		Quantity:   decimal.NewFromFloat(100.0),
		Price:      decimal.NewFromFloat(50.25),
		Commission: decimal.NewFromFloat(2.50),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25)).Sub(decimal.NewFromFloat(2.50))
	result := trade.GetNetValue()

	if !result.Equal(expected) {
		t.Errorf("GetNetValue() = %v, want %v", result, expected)
	}
}

func TestTrade_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		trade    *Trade
		expected bool
	}{
		{
			name:     "Buy trade",
			trade:    &Trade{Side: OrderSideBuy},
			expected: true,
		},
		{
			name:     "Sell trade",
			trade:    &Trade{Side: OrderSideSell},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.trade.IsBuy()
			if result != tt.expected {
				t.Errorf("IsBuy() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrade_IsSell(t *testing.T) {
	tests := []struct {
		name     string
		trade    *Trade
		expected bool
	}{
		{
			name:     "Buy trade",
			trade:    &Trade{Side: OrderSideBuy},
			expected: false,
		},
		{
			name:     "Sell trade",
			trade:    &Trade{Side: OrderSideSell},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.trade.IsSell()
			if result != tt.expected {
				t.Errorf("IsSell() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrade_GetPositionSide(t *testing.T) {
	tests := []struct {
		name     string
		trade    *Trade
		expected PositionSide
	}{
		{
			name:     "Buy trade returns long position",
			trade:    &Trade{Side: OrderSideBuy},
			expected: PositionSideLong,
		},
		{
			name:     "Sell trade returns short position",
			trade:    &Trade{Side: OrderSideSell},
			expected: PositionSideShort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.trade.GetPositionSide()
			if result != tt.expected {
				t.Errorf("GetPositionSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrade_GetCommissionPercentage(t *testing.T) {
	tests := []struct {
		name     string
		trade    *Trade
		expected decimal.Decimal
	}{
		{
			name: "Trade with commission",
			trade: &Trade{
				Quantity:   decimal.NewFromFloat(100.0),
				Price:      decimal.NewFromFloat(50.25),
				Commission: decimal.NewFromFloat(2.50),
			},
			expected: decimal.NewFromFloat(2.50).Div(decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))).Mul(decimal.NewFromInt(100)),
		},
		{
			name: "Trade with zero total value",
			trade: &Trade{
				Quantity:   decimal.Zero,
				Price:      decimal.NewFromFloat(50.25),
				Commission: decimal.NewFromFloat(2.50),
			},
			expected: decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.trade.GetCommissionPercentage()
			if !result.Equal(tt.expected) {
				t.Errorf("GetCommissionPercentage() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestTrade_String(t *testing.T) {
	trade := &Trade{
		ID:         uuid.New(),
		Side:       OrderSideBuy,
		Type:       OrderTypeMarket,
		Quantity:   decimal.NewFromFloat(100.0),
		Price:      decimal.NewFromFloat(50.25),
		Commission: decimal.NewFromFloat(2.50),
	}

	expected := "Trade{ID: trade_123, Side: Buy, Type: Market, Quantity: 100, Price: 50.25, Commission: 2.5}"
	result := trade.String()

	if result != expected {
		t.Errorf("String() = %v, want %v", result, expected)
	}
}
