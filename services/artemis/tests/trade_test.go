package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewTrade(t *testing.T) {
	tests := []struct {
		name       string
		side       models.OrderSide
		quantity   decimal.Decimal
		price      decimal.Decimal
		commission decimal.Decimal
		createdAt  time.Time
		expectErr  bool
	}{
		{
			name:       "Valid trade",
			side:       models.OrderSideBuy,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(50.25),
			commission: decimal.NewFromFloat(2.50),
			createdAt:  time.Now(),
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       models.OrderSideBuy,
			quantity:   decimal.Zero,
			price:      decimal.NewFromFloat(50.25),
			commission: decimal.NewFromFloat(2.50),
			createdAt:  time.Now(),
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       models.OrderSideBuy,
			quantity:   decimal.NewFromFloat(-100.0),
			price:      decimal.NewFromFloat(50.25),
			commission: decimal.NewFromFloat(2.50),
			expectErr:  true,
		},
		{
			name:       "Invalid price (zero)",
			side:       models.OrderSideBuy,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.Zero,
			commission: decimal.NewFromFloat(2.50),
			createdAt:  time.Now(),
			expectErr:  true,
		},
		{
			name:       "Invalid price (negative)",
			side:       models.OrderSideBuy,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(-50.25),
			commission: decimal.NewFromFloat(2.50),
			createdAt:  time.Now(),
			expectErr:  true,
		},
		{
			name:       "Invalid commission (negative)",
			side:       models.OrderSideBuy,
			quantity:   decimal.NewFromFloat(100.0),
			price:      decimal.NewFromFloat(50.25),
			commission: decimal.NewFromFloat(-2.50),
			createdAt:  time.Now(),
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade, err := models.NewTrade(tt.side, tt.quantity, tt.price, tt.commission, tt.createdAt)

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

			if trade.Id == uuid.Nil {
				t.Error("Expected trade ID to be set")
			}
			if trade.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, trade.Side)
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
			if trade.CreatedAt.IsZero() {
				t.Error("Expected CreatedAt to be set")
			}
		})
	}
}

func TestTrade_GetTotalValue(t *testing.T) {
	trade := &models.Trade{
		Id:         uuid.New(),
		Quantity:   decimal.NewFromFloat(100.0),
		Price:      decimal.NewFromFloat(50.25),
		Commission: decimal.NewFromFloat(2.50),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := trade.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestTrade_GetNetValue(t *testing.T) {
	trade := &models.Trade{
		Id:         uuid.New(),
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
		trade    *models.Trade
		expected bool
	}{
		{
			name:     "Buy trade",
			trade:    &models.Trade{Side: models.OrderSideBuy},
			expected: true,
		},
		{
			name:     "Sell trade",
			trade:    &models.Trade{Side: models.OrderSideSell},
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
		trade    *models.Trade
		expected bool
	}{
		{
			name:     "Buy trade",
			trade:    &models.Trade{Side: models.OrderSideBuy},
			expected: false,
		},
		{
			name:     "Sell trade",
			trade:    &models.Trade{Side: models.OrderSideSell},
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

func TestTrade_String(t *testing.T) {
	tests := []struct {
		name     string
		trade    *models.Trade
		expected string
	}{
		{
			name: "Buy trade string representation",
			trade: &models.Trade{
				Id:         uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
				Side:       models.OrderSideBuy,
				Quantity:   decimal.NewFromFloat(100.0),
				Price:      decimal.NewFromFloat(50.25),
				Commission: decimal.NewFromFloat(2.50),
			},
			expected: "Trade{Id: 123e4567-e89b-12d3-a456-426614174000, Side: buy, Quantity: 100, Price: 50.25, Commission: 2.5}",
		},
		{
			name: "Sell trade string representation",
			trade: &models.Trade{
				Id:         uuid.MustParse("987fcdeb-51a2-43d7-8f9e-123456789abc"),
				Side:       models.OrderSideSell,
				Quantity:   decimal.NewFromFloat(50.0),
				Price:      decimal.NewFromFloat(25.75),
				Commission: decimal.NewFromFloat(1.25),
			},
			expected: "Trade{Id: 987fcdeb-51a2-43d7-8f9e-123456789abc, Side: sell, Quantity: 50, Price: 25.75, Commission: 1.25}",
		},
		{
			name: "Trade with zero commission",
			trade: &models.Trade{
				Id:         uuid.MustParse("456e7890-e89b-12d3-a456-426614174000"),
				Side:       models.OrderSideBuy,
				Quantity:   decimal.NewFromFloat(10.0),
				Price:      decimal.NewFromFloat(100.0),
				Commission: decimal.Zero,
			},
			expected: "Trade{Id: 456e7890-e89b-12d3-a456-426614174000, Side: buy, Quantity: 10, Price: 100, Commission: 0}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.trade.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}
