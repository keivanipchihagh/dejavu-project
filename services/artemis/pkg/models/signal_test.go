package models

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewSignal(t *testing.T) {
	createdAt := time.Now()
	price := decimal.NewFromFloat(100.0)

	signal, err := NewSignal(SignalSideBuy, price, createdAt)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if signal.Id == uuid.Nil {
		t.Error("Expected signal ID to be set")
	}
	if signal.Side != SignalSideBuy {
		t.Errorf("Expected signal type to be SignalSideBuy, got %v", signal.Side)
	}
	if signal.CreatedAt != createdAt {
		t.Errorf("Expected timestamp to be %v, got %v", createdAt, signal.CreatedAt)
	}
	if signal.Price != price {
		t.Errorf("Expected price to be %v, got %v", price, signal.Price)
	}
}

func TestSignal_IsBuy(t *testing.T) {
	tests := []struct {
		name     string
		signal   *Signal
		expected bool
	}{
		{
			name:     "Buy signal is buy",
			signal:   &Signal{Side: SignalSideBuy},
			expected: true,
		},
		{
			name:     "Sell signal is not buy",
			signal:   &Signal{Side: SignalSideSell},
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
		signal   *Signal
		expected bool
	}{
		{
			name:     "Buy signal is not sell",
			signal:   &Signal{Side: SignalSideBuy},
			expected: false,
		},
		{
			name:     "Sell signal is sell",
			signal:   &Signal{Side: SignalSideSell},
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

func TestSignal_GetOrderSide(t *testing.T) {
	tests := []struct {
		name     string
		signal   *Signal
		expected OrderSide
	}{
		{
			name:     "Buy signal returns buy order side",
			signal:   &Signal{Side: SignalSideBuy},
			expected: OrderSideBuy,
		},
		{
			name:     "Sell signal returns sell order side",
			signal:   &Signal{Side: SignalSideSell},
			expected: OrderSideSell,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.GetOrderSide()
			if result != tt.expected {
				t.Errorf("GetOrderSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignal_GetPositionSide(t *testing.T) {
	tests := []struct {
		name     string
		signal   *Signal
		expected PositionSide
	}{
		{
			name:     "Buy signal returns long position side",
			signal:   &Signal{Side: SignalSideBuy},
			expected: PositionSideLong,
		},
		{
			name:     "Sell signal returns short position side",
			signal:   &Signal{Side: SignalSideSell},
			expected: PositionSideShort,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.GetPositionSide()
			if result != tt.expected {
				t.Errorf("GetPositionSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}
