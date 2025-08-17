package models

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestNewPosition(t *testing.T) {
	signal := &Signal{
		Type: SignalTypeBuy,
	}

	tests := []struct {
		name       string
		side       PositionSide
		quantity   decimal.Decimal
		entryPrice decimal.Decimal
		signal     Signal
		expectErr  bool
	}{
		{
			name:       "Valid long position",
			side:       PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  false,
		},
		{
			name:       "Valid short position",
			side:       PositionSideShort,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     Signal{Type: SignalTypeSell},
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       PositionSideLong,
			quantity:   decimal.Zero,
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       PositionSideLong,
			quantity:   decimal.NewFromFloat(-100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid entry price (negative)",
			side:       PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(-50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid signal (hold)",
			side:       PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     Signal{Type: SignalTypeHold},
			expectErr:  true,
		},
		{
			name:       "Side mismatch with signal",
			side:       PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     Signal{Type: SignalTypeSell},
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			position, err := NewPosition(tt.side, tt.quantity, tt.entryPrice, tt.signal)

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

			if position.ID == "" {
				t.Error("Expected position ID to be set")
			}
			if position.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, position.Side)
			}
			if !position.Quantity.Equal(tt.quantity) {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, position.Quantity)
			}
			if !position.EntryPrice.Equal(tt.entryPrice) {
				t.Errorf("Expected entry price to be %v, got %v", tt.entryPrice, position.EntryPrice)
			}
			if !position.CurrentPrice.Equal(tt.entryPrice) {
				t.Errorf("Expected current price to be %v, got %v", tt.entryPrice, position.CurrentPrice)
			}
			if position.Status != PositionStatusOpen {
				t.Errorf("Expected status to be PositionStatusOpen, got %v", position.Status)
			}
		})
	}
}

func TestPosition_GetPositionValue(t *testing.T) {
	position := &Position{
		Quantity:     decimal.NewFromFloat(100.0),
		CurrentPrice: decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := position.GetPositionValue()

	if !result.Equal(expected) {
		t.Errorf("GetPositionValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetEntryValue(t *testing.T) {
	position := &Position{
		Quantity:   decimal.NewFromFloat(100.0),
		EntryPrice: decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := position.GetEntryValue()

	if !result.Equal(expected) {
		t.Errorf("GetEntryValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetUnrealizedPnL(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected decimal.Decimal
	}{
		{
			name: "Long position with profit",
			position: &Position{
				Side:         PositionSideLong,
				Quantity:     decimal.NewFromFloat(100.0),
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(55.0),
			},
			expected: decimal.NewFromFloat(55.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Long position with loss",
			position: &Position{
				Side:         PositionSideLong,
				Quantity:     decimal.NewFromFloat(100.0),
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(45.0),
			},
			expected: decimal.NewFromFloat(45.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Short position with profit",
			position: &Position{
				Side:         PositionSideShort,
				Quantity:     decimal.NewFromFloat(100.0),
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(45.0),
			},
			expected: decimal.NewFromFloat(50.0).Sub(decimal.NewFromFloat(45.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Short position with loss",
			position: &Position{
				Side:         PositionSideShort,
				Quantity:     decimal.NewFromFloat(100.0),
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(55.0),
			},
			expected: decimal.NewFromFloat(50.0).Sub(decimal.NewFromFloat(55.0)).Mul(decimal.NewFromFloat(100.0)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.GetUnrealizedPnL()
			if !result.Equal(tt.expected) {
				t.Errorf("GetUnrealizedPnL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_GetPnL(t *testing.T) {
	position := &Position{
		Side:         PositionSideLong,
		Quantity:     decimal.NewFromFloat(100.0),
		EntryPrice:   decimal.NewFromFloat(50.0),
		CurrentPrice: decimal.NewFromFloat(55.0),
	}

	expected := decimal.NewFromFloat(55.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0))
	result := position.GetPnL()

	if !result.Equal(expected) {
		t.Errorf("GetPnL() = %v, want %v", result, expected)
	}
}

func TestPosition_UpdateCurrentPrice(t *testing.T) {
	tests := []struct {
		name             string
		position         *Position
		newPrice         decimal.Decimal
		expectStopLoss   bool
		expectTakeProfit bool
		expectErr        bool
	}{
		{
			name: "Valid price update",
			position: &Position{
				Status:       PositionStatusOpen,
				CurrentPrice: decimal.NewFromFloat(50.0),
			},
			newPrice:         decimal.NewFromFloat(55.0),
			expectStopLoss:   false,
			expectTakeProfit: false,
			expectErr:        false,
		},
		{
			name: "Invalid price (negative)",
			position: &Position{
				Status: PositionStatusOpen,
			},
			newPrice:         decimal.NewFromFloat(-10.0),
			expectStopLoss:   false,
			expectTakeProfit: false,
			expectErr:        true,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			newPrice:         decimal.NewFromFloat(55.0),
			expectStopLoss:   false,
			expectTakeProfit: false,
			expectErr:        false,
		},
		{
			name: "Long position with stop loss hit",
			position: &Position{
				Status:       PositionStatusOpen,
				Side:         PositionSideLong,
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(50.0),
				StopLoss:     &[]decimal.Decimal{decimal.NewFromFloat(45.0)}[0],
			},
			newPrice:         decimal.NewFromFloat(44.0),
			expectStopLoss:   true,
			expectTakeProfit: false,
			expectErr:        false,
		},
		{
			name: "Short position with stop loss hit",
			position: &Position{
				Status:       PositionStatusOpen,
				Side:         PositionSideShort,
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(50.0),
				StopLoss:     &[]decimal.Decimal{decimal.NewFromFloat(55.0)}[0],
			},
			newPrice:         decimal.NewFromFloat(56.0),
			expectStopLoss:   true,
			expectTakeProfit: false,
			expectErr:        false,
		},
		{
			name: "Long position with take profit hit",
			position: &Position{
				Status:       PositionStatusOpen,
				Side:         PositionSideLong,
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(50.0),
				TakeProfit:   &[]decimal.Decimal{decimal.NewFromFloat(60.0)}[0],
			},
			newPrice:         decimal.NewFromFloat(61.0),
			expectStopLoss:   false,
			expectTakeProfit: true,
			expectErr:        false,
		},
		{
			name: "Short position with take profit hit",
			position: &Position{
				Status:       PositionStatusOpen,
				Side:         PositionSideShort,
				EntryPrice:   decimal.NewFromFloat(50.0),
				CurrentPrice: decimal.NewFromFloat(50.0),
				TakeProfit:   &[]decimal.Decimal{decimal.NewFromFloat(40.0)}[0],
			},
			newPrice:         decimal.NewFromFloat(39.0),
			expectStopLoss:   false,
			expectTakeProfit: true,
			expectErr:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stopLossHit, takeProfitHit, err := tt.position.UpdateCurrentPrice(tt.newPrice)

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

			if !tt.position.CurrentPrice.Equal(tt.newPrice) {
				t.Errorf("Expected current price to be %v, got %v", tt.newPrice, tt.position.CurrentPrice)
			}

			if stopLossHit != tt.expectStopLoss {
				t.Errorf("Expected stop loss hit to be %v, got %v", tt.expectStopLoss, stopLossHit)
			}

			if takeProfitHit != tt.expectTakeProfit {
				t.Errorf("Expected take profit hit to be %v, got %v", tt.expectTakeProfit, takeProfitHit)
			}
		})
	}
}

func TestPosition_AddQuantity(t *testing.T) {
	tests := []struct {
		name      string
		position  *Position
		deltaQty  decimal.Decimal
		price     decimal.Decimal
		expectErr bool
	}{
		{
			name: "Valid quantity addition",
			position: &Position{
				Status:     PositionStatusOpen,
				Quantity:   decimal.NewFromFloat(100.0),
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			deltaQty:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(55.0),
			expectErr: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			deltaQty:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(55.0),
			expectErr: true,
		},
		{
			name: "Invalid quantity (zero)",
			position: &Position{
				Status: PositionStatusOpen,
			},
			deltaQty:  decimal.Zero,
			price:     decimal.NewFromFloat(55.0),
			expectErr: true,
		},
		{
			name: "Invalid price (negative)",
			position: &Position{
				Status: PositionStatusOpen,
			},
			deltaQty:  decimal.NewFromFloat(50.0),
			price:     decimal.NewFromFloat(-55.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalQty := tt.position.Quantity
			originalEntryPrice := tt.position.EntryPrice

			err := tt.position.AddQuantity(tt.deltaQty, tt.price)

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

			expectedQty := originalQty.Add(tt.deltaQty)
			if !tt.position.Quantity.Equal(expectedQty) {
				t.Errorf("Expected quantity to be %v, got %v", expectedQty, tt.position.Quantity)
			}

			// Check that entry price was recalculated as weighted average
			totalValue := originalQty.Mul(originalEntryPrice).Add(tt.deltaQty.Mul(tt.price))
			expectedEntryPrice := totalValue.Div(expectedQty)
			if !tt.position.EntryPrice.Equal(expectedEntryPrice) {
				t.Errorf("Expected entry price to be %v, got %v", expectedEntryPrice, tt.position.EntryPrice)
			}

			if tt.position.Status != PositionStatusOpen {
				t.Errorf("Expected status to be PositionStatusOpen, got %v", tt.position.Status)
			}
		})
	}
}

func TestPosition_ReduceQuantity(t *testing.T) {
	tests := []struct {
		name      string
		position  *Position
		delta     decimal.Decimal
		expectErr bool
	}{
		{
			name: "Valid quantity reduction",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			delta:     decimal.NewFromFloat(50.0),
			expectErr: false,
		},
		{
			name: "Full reduction",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			delta:     decimal.NewFromFloat(100.0),
			expectErr: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			delta:     decimal.NewFromFloat(50.0),
			expectErr: true,
		},
		{
			name: "Invalid delta (zero)",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			delta:     decimal.Zero,
			expectErr: true,
		},
		{
			name: "Invalid delta (exceeds quantity)",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			delta:     decimal.NewFromFloat(150.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalQty := tt.position.Quantity

			err := tt.position.ReduceQuantity(tt.delta)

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

			expectedQty := originalQty.Sub(tt.delta)
			if !tt.position.Quantity.Equal(expectedQty) {
				t.Errorf("Expected quantity to be %v, got %v", expectedQty, tt.position.Quantity)
			}

			if expectedQty.Equal(decimal.Zero) {
				if tt.position.Status != PositionStatusClosed {
					t.Errorf("Expected status to be PositionStatusClosed, got %v", tt.position.Status)
				}
			} else {
				if tt.position.Status != PositionStatusPartiallyClosed {
					t.Errorf("Expected status to be PositionStatusPartiallyClosed, got %v", tt.position.Status)
				}
			}
		})
	}
}

func TestPosition_ClosePosition(t *testing.T) {
	tests := []struct {
		name      string
		position  *Position
		expectErr bool
	}{
		{
			name: "Close open position",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			expectErr: false,
		},
		{
			name: "Close partially closed position",
			position: &Position{
				Status:   PositionStatusPartiallyClosed,
				Quantity: decimal.NewFromFloat(50.0),
			},
			expectErr: false,
		},
		{
			name: "Close already closed position",
			position: &Position{
				Status:   PositionStatusClosed,
				Quantity: decimal.Zero,
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.position.ClosePosition()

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

			if !tt.position.Quantity.Equal(decimal.Zero) {
				t.Errorf("Expected quantity to be 0, got %v", tt.position.Quantity)
			}

			if tt.position.Status != PositionStatusClosed {
				t.Errorf("Expected status to be PositionStatusClosed, got %v", tt.position.Status)
			}
		})
	}
}

func TestPosition_IsOpen(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected bool
	}{
		{
			name: "Open position",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			expected: true,
		},
		{
			name: "Partially closed position",
			position: &Position{
				Status: PositionStatusPartiallyClosed,
			},
			expected: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.IsOpen()
			if result != tt.expected {
				t.Errorf("IsOpen() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_IsPartiallyClosed(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected bool
	}{
		{
			name: "Open position",
			position: &Position{
				Status: PositionStatusOpen,
			},
			expected: false,
		},
		{
			name: "Partially closed position",
			position: &Position{
				Status: PositionStatusPartiallyClosed,
			},
			expected: true,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.IsPartiallyClosed()
			if result != tt.expected {
				t.Errorf("IsPartiallyClosed() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_IsClosed(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected bool
	}{
		{
			name: "Open position",
			position: &Position{
				Status:   PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			expected: false,
		},
		{
			name: "Partially closed position",
			position: &Position{
				Status:   PositionStatusPartiallyClosed,
				Quantity: decimal.NewFromFloat(50.0),
			},
			expected: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.IsClosed()
			if result != tt.expected {
				t.Errorf("IsClosed() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_SetStopLoss(t *testing.T) {
	tests := []struct {
		name      string
		position  *Position
		price     decimal.Decimal
		expectErr bool
	}{
		{
			name: "Valid stop loss for long position",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(45.0),
			expectErr: false,
		},
		{
			name: "Valid stop loss for short position",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideShort,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(55.0),
			expectErr: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			price:     decimal.NewFromFloat(45.0),
			expectErr: true,
		},
		{
			name: "Invalid price (negative)",
			position: &Position{
				Status: PositionStatusOpen,
			},
			price:     decimal.NewFromFloat(-10.0),
			expectErr: true,
		},
		{
			name: "Long position with stop loss >= entry price",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(50.0),
			expectErr: true,
		},
		{
			name: "Short position with stop loss <= entry price",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideShort,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(50.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.position.SetStopLoss(tt.price)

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

			if tt.position.StopLoss == nil || !tt.position.StopLoss.Equal(tt.price) {
				t.Errorf("Expected stop loss to be set to %v, got %v", tt.price, tt.position.StopLoss)
			}
		})
	}
}

func TestPosition_SetTakeProfit(t *testing.T) {
	tests := []struct {
		name      string
		position  *Position
		price     decimal.Decimal
		expectErr bool
	}{
		{
			name: "Valid take profit for long position",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(55.0),
			expectErr: false,
		},
		{
			name: "Valid take profit for short position",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideShort,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(45.0),
			expectErr: false,
		},
		{
			name: "Closed position",
			position: &Position{
				Status: PositionStatusClosed,
			},
			price:     decimal.NewFromFloat(55.0),
			expectErr: true,
		},
		{
			name: "Invalid price (negative)",
			position: &Position{
				Status: PositionStatusOpen,
			},
			price:     decimal.NewFromFloat(-10.0),
			expectErr: true,
		},
		{
			name: "Long position with take profit <= entry price",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(50.0),
			expectErr: true,
		},
		{
			name: "Short position with take profit >= entry price",
			position: &Position{
				Status:     PositionStatusOpen,
				Side:       PositionSideShort,
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			price:     decimal.NewFromFloat(50.0),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.position.SetTakeProfit(tt.price)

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

			if tt.position.TakeProfit == nil || !tt.position.TakeProfit.Equal(tt.price) {
				t.Errorf("Expected take profit to be set to %v, got %v", tt.price, tt.position.TakeProfit)
			}
		})
	}
}

func TestPosition_GetRiskRewardRatio(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected decimal.Decimal
	}{
		{
			name: "Position with stop loss and take profit",
			position: &Position{
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
				StopLoss:   &[]decimal.Decimal{decimal.NewFromFloat(45.0)}[0],
				TakeProfit: &[]decimal.Decimal{decimal.NewFromFloat(60.0)}[0],
			},
			expected: decimal.NewFromFloat(60.0).Sub(decimal.NewFromFloat(50.0)).Div(decimal.NewFromFloat(50.0).Sub(decimal.NewFromFloat(45.0))), // 10/5 = 2
		},
		{
			name: "Position without stop loss",
			position: &Position{
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
				TakeProfit: &[]decimal.Decimal{decimal.NewFromFloat(60.0)}[0],
			},
			expected: decimal.Zero,
		},
		{
			name: "Position without take profit",
			position: &Position{
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
				StopLoss:   &[]decimal.Decimal{decimal.NewFromFloat(45.0)}[0],
			},
			expected: decimal.Zero,
		},
		{
			name: "Position with zero risk",
			position: &Position{
				Side:       PositionSideLong,
				EntryPrice: decimal.NewFromFloat(50.0),
				StopLoss:   &[]decimal.Decimal{decimal.NewFromFloat(50.0)}[0],
				TakeProfit: &[]decimal.Decimal{decimal.NewFromFloat(60.0)}[0],
			},
			expected: decimal.Zero,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.GetRiskRewardRatio()
			if !result.Equal(tt.expected) {
				t.Errorf("GetRiskRewardRatio() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_GetOrderSide(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected OrderSide
	}{
		{
			name:     "Long position",
			position: &Position{Side: PositionSideLong},
			expected: OrderSideBuy,
		},
		{
			name:     "Short position",
			position: &Position{Side: PositionSideShort},
			expected: OrderSideSell,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.GetOrderSide()
			if result != tt.expected {
				t.Errorf("GetOrderSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_GetOppositeOrderSide(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected OrderSide
	}{
		{
			name:     "Long position",
			position: &Position{Side: PositionSideLong},
			expected: OrderSideSell,
		},
		{
			name:     "Short position",
			position: &Position{Side: PositionSideShort},
			expected: OrderSideBuy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.GetOppositeOrderSide()
			if result != tt.expected {
				t.Errorf("GetOppositeOrderSide() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_IsLong(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected bool
	}{
		{
			name:     "Long position",
			position: &Position{Side: PositionSideLong},
			expected: true,
		},
		{
			name:     "Short position",
			position: &Position{Side: PositionSideShort},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.IsLong()
			if result != tt.expected {
				t.Errorf("IsLong() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_IsShort(t *testing.T) {
	tests := []struct {
		name     string
		position *Position
		expected bool
	}{
		{
			name:     "Long position",
			position: &Position{Side: PositionSideLong},
			expected: false,
		},
		{
			name:     "Short position",
			position: &Position{Side: PositionSideShort},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.position.IsShort()
			if result != tt.expected {
				t.Errorf("IsShort() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_String(t *testing.T) {
	position := &Position{
		ID:           "position_123",
		Side:         PositionSideLong,
		Quantity:     decimal.NewFromFloat(100.0),
		EntryPrice:   decimal.NewFromFloat(50.0),
		CurrentPrice: decimal.NewFromFloat(55.0),
	}

	expected := "Position{ID: position_123, Side: Long, Quantity: 100, EntryPrice: 50, CurrentPrice: 55}"
	result := position.String()

	if result != expected {
		t.Errorf("String() = %v, want %v", result, expected)
	}
}
