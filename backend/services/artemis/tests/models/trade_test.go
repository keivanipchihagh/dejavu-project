package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

func TestNewTrade(t *testing.T) {
	tests := []struct {
		name       string
		side       models.OrderSide
		quantity   float64
		price      float64
		commission float64
		createdAt  time.Time
	}{
		{
			name:       "Valid buy trade",
			side:       models.OrderSideBuy,
			quantity:   100.0,
			price:      50.25,
			commission: 2.50,
			createdAt:  time.Now(),
		},
		{
			name:       "Valid sell trade",
			side:       models.OrderSideSell,
			quantity:   100.0,
			price:      50.25,
			commission: 2.50,
			createdAt:  time.Now(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trade, err := models.NewTrade(tt.side, tt.quantity, tt.price, tt.commission, tt.createdAt)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			if trade.Id == uuid.Nil {
				t.Error("Expected trade ID to be set")
			}
			if trade.Side != tt.side {
				t.Errorf("Expected side %v, got %v", tt.side, trade.Side)
			}
			if trade.Quantity != tt.quantity {
				t.Errorf("Expected quantity %v, got %v", tt.quantity, trade.Quantity)
			}
			if trade.Price != tt.price {
				t.Errorf("Expected price %v, got %v", tt.price, trade.Price)
			}
			if trade.Commission != tt.commission {
				t.Errorf("Expected commission %v, got %v", tt.commission, trade.Commission)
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
		Side:       models.OrderSideBuy,
		Quantity:   100.0,
		Price:      50.25,
		Commission: 2.50,
	}
	if got, want := trade.GetTotalValue(), 100.0*50.25; got != want {
		t.Errorf("GetTotalValue() = %v, want %v", got, want)
	}
}

func TestTrade_GetNetValue(t *testing.T) {
	t.Run("buy net value is negative (cash out)", func(t *testing.T) {
		trade := &models.Trade{Side: models.OrderSideBuy, Quantity: 100, Price: 50, Commission: 2.5}
		got := trade.GetNetValue()
		want := -(100*50.0 + 2.5)
		if got != want {
			t.Errorf("GetNetValue() = %v, want %v", got, want)
		}
	})
	t.Run("sell net value is positive (cash in)", func(t *testing.T) {
		trade := &models.Trade{Side: models.OrderSideSell, Quantity: 100, Price: 50, Commission: 2.5}
		got := trade.GetNetValue()
		want := 100*50.0 - 2.5
		if got != want {
			t.Errorf("GetNetValue() = %v, want %v", got, want)
		}
	})
}

func TestTrade_IsBuy(t *testing.T) {
	buy := &models.Trade{Side: models.OrderSideBuy, Quantity: 100}
	sell := &models.Trade{Side: models.OrderSideSell, Quantity: 100}
	if !buy.IsBuy() {
		t.Error("expected buy.IsBuy() to be true")
	}
	if sell.IsBuy() {
		t.Error("expected sell.IsBuy() to be false")
	}
}

func TestTrade_IsSell(t *testing.T) {
	buy := &models.Trade{Side: models.OrderSideBuy, Quantity: 100}
	sell := &models.Trade{Side: models.OrderSideSell, Quantity: 100}
	if buy.IsSell() {
		t.Error("expected buy.IsSell() to be false")
	}
	if !sell.IsSell() {
		t.Error("expected sell.IsSell() to be true")
	}
}

func TestTrade_String(t *testing.T) {
	tr := &models.Trade{
		Id:         uuid.MustParse("123e4567-e89b-12d3-a456-426614174000"),
		Side:       models.OrderSideBuy,
		Quantity:   100,
		Price:      50.25,
		Commission: 2.50,
	}
	want := "Trade{Id: 123e4567-e89b-12d3-a456-426614174000, Side: buy, Quantity: 100, Price: 50.25, Commission: 2.5}"
	if got := tr.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
