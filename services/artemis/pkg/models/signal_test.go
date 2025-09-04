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

	signal := NewSignal(SignalSideBuy, createdAt, price)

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
			result := tt.signal.Side.IsBuy()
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
			result := tt.signal.Side.IsSell()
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

func TestSignal_SetStopLoss(t *testing.T) {
	signal := &Signal{}

	// Test valid stop loss
	stopLoss := decimal.NewFromFloat(90.0)
	err := signal.SetStopLoss(stopLoss)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if signal.StopLoss == nil || !signal.StopLoss.Equal(stopLoss) {
		t.Errorf("Expected stop loss to be set to %v, got %v", stopLoss, signal.StopLoss)
	}

	// Test invalid stop loss (negative)
	negativeStopLoss := decimal.NewFromFloat(-10.0)
	err = signal.SetStopLoss(negativeStopLoss)
	if err == nil {
		t.Error("Expected error for negative stop loss")
	}
}

func TestSignal_SetTakeProfit(t *testing.T) {
	signal := &Signal{}

	// Test valid take profit
	takeProfit := decimal.NewFromFloat(110.0)
	err := signal.SetTakeProfit(takeProfit)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if signal.TakeProfit == nil || !signal.TakeProfit.Equal(takeProfit) {
		t.Errorf("Expected take profit to be set to %v, got %v", takeProfit, signal.TakeProfit)
	}

	// Test invalid take profit (negative)
	negativeTakeProfit := decimal.NewFromFloat(-10.0)
	err = signal.SetTakeProfit(negativeTakeProfit)
	if err == nil {
		t.Error("Expected error for negative take profit")
	}
}

func TestSignal_HasStopLoss(t *testing.T) {
	stopLoss := decimal.NewFromFloat(90.0)
	tests := []struct {
		name     string
		signal   *Signal
		expected bool
	}{
		{
			name:     "Signal with stop loss",
			signal:   &Signal{StopLoss: &stopLoss},
			expected: true,
		},
		{
			name:     "Signal without stop loss",
			signal:   &Signal{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.HasStopLoss()
			if result != tt.expected {
				t.Errorf("HasStopLoss() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignal_HasTakeProfit(t *testing.T) {
	takeProfit := decimal.NewFromFloat(110.0)
	tests := []struct {
		name     string
		signal   *Signal
		expected bool
	}{
		{
			name:     "Signal with take profit",
			signal:   &Signal{TakeProfit: &takeProfit},
			expected: true,
		},
		{
			name:     "Signal without take profit",
			signal:   &Signal{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.HasTakeProfit()
			if result != tt.expected {
				t.Errorf("HasTakeProfit() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignal_GetStopLoss(t *testing.T) {
	stopLoss := decimal.NewFromFloat(90.0)
	tests := []struct {
		name     string
		signal   *Signal
		expected *decimal.Decimal
	}{
		{
			name:     "Signal with stop loss",
			signal:   &Signal{StopLoss: &stopLoss},
			expected: &stopLoss,
		},
		{
			name:     "Signal without stop loss",
			signal:   &Signal{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.GetStopLoss()
			if result != tt.expected {
				t.Errorf("GetStopLoss() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSignal_GetTakeProfit(t *testing.T) {
	takeProfit := decimal.NewFromFloat(110.0)
	tests := []struct {
		name     string
		signal   *Signal
		expected *decimal.Decimal
	}{
		{
			name:     "Signal with take profit",
			signal:   &Signal{TakeProfit: &takeProfit},
			expected: &takeProfit,
		},
		{
			name:     "Signal without take profit",
			signal:   &Signal{},
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.GetTakeProfit()
			if result != tt.expected {
				t.Errorf("GetTakeProfit() = %v, want %v", result, tt.expected)
			}
		})
	}
}
