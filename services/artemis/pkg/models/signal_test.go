package models

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestNewSignal(t *testing.T) {
	timestamp := time.Now()
	price := decimal.NewFromFloat(100.0)

	signal := NewSignal(SignalTypeBuy, timestamp, price)

	if signal.ID == "" {
		t.Error("Expected signal ID to be set")
	}
	if signal.Type != SignalTypeBuy {
		t.Errorf("Expected signal type to be SignalTypeBuy, got %v", signal.Type)
	}
	if signal.Timestamp != timestamp {
		t.Errorf("Expected timestamp to be %v, got %v", timestamp, signal.Timestamp)
	}
	if signal.Price != price {
		t.Errorf("Expected price to be %v, got %v", price, signal.Price)
	}
}

func TestSignal_IsActionable(t *testing.T) {
	tests := []struct {
		name     string
		signal   *Signal
		expected bool
	}{
		{
			name:     "Buy signal is actionable",
			signal:   &Signal{Type: SignalTypeBuy},
			expected: true,
		},
		{
			name:     "Sell signal is actionable",
			signal:   &Signal{Type: SignalTypeSell},
			expected: true,
		},
		{
			name:     "Hold signal is not actionable",
			signal:   &Signal{Type: SignalTypeHold},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.IsActionable()
			if result != tt.expected {
				t.Errorf("IsActionable() = %v, want %v", result, tt.expected)
			}
		})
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
			signal:   &Signal{Type: SignalTypeBuy},
			expected: true,
		},
		{
			name:     "Sell signal is not buy",
			signal:   &Signal{Type: SignalTypeSell},
			expected: false,
		},
		{
			name:     "Hold signal is not buy",
			signal:   &Signal{Type: SignalTypeHold},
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
			signal:   &Signal{Type: SignalTypeBuy},
			expected: false,
		},
		{
			name:     "Sell signal is sell",
			signal:   &Signal{Type: SignalTypeSell},
			expected: true,
		},
		{
			name:     "Hold signal is not sell",
			signal:   &Signal{Type: SignalTypeHold},
			expected: false,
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

func TestSignal_IsHold(t *testing.T) {
	tests := []struct {
		name     string
		signal   *Signal
		expected bool
	}{
		{
			name:     "Buy signal is not hold",
			signal:   &Signal{Type: SignalTypeBuy},
			expected: false,
		},
		{
			name:     "Sell signal is not hold",
			signal:   &Signal{Type: SignalTypeSell},
			expected: false,
		},
		{
			name:     "Hold signal is hold",
			signal:   &Signal{Type: SignalTypeHold},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.signal.IsHold()
			if result != tt.expected {
				t.Errorf("IsHold() = %v, want %v", result, tt.expected)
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
			signal:   &Signal{Type: SignalTypeBuy},
			expected: OrderSideBuy,
		},
		{
			name:     "Sell signal returns sell order side",
			signal:   &Signal{Type: SignalTypeSell},
			expected: OrderSideSell,
		},
		{
			name:     "Hold signal returns invalid order side",
			signal:   &Signal{Type: SignalTypeHold},
			expected: OrderSide(-1),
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
			signal:   &Signal{Type: SignalTypeBuy},
			expected: PositionSideLong,
		},
		{
			name:     "Sell signal returns short position side",
			signal:   &Signal{Type: SignalTypeSell},
			expected: PositionSideShort,
		},
		{
			name:     "Hold signal returns invalid position side",
			signal:   &Signal{Type: SignalTypeHold},
			expected: PositionSide(-1),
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

func TestSignal_String(t *testing.T) {
	quantity := decimal.NewFromFloat(100.0)
	price := decimal.NewFromFloat(100.0)
	signal := &Signal{
		ID:        "signal_123",
		Type:      SignalTypeBuy,
		Quantity:  quantity,
		Timestamp: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		Price:     price,
	}

	expected := "Signal{ID: signal_123, Type: Buy, Quantity: 100.00000000, Timestamp: 2023-01-01 12:00:00 +0000 UTC, Price: 100.00000000}"
	result := signal.String()

	if result != expected {
		t.Errorf("String() = %v, want %v", result, expected)
	}
}
