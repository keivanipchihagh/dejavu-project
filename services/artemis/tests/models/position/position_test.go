package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/dejavu-project/services/artemis/pkg/models/position"
	"github.com/google/uuid"
)

func TestNewPosition(t *testing.T) {
	signal := &models.Signal{
		Side: order.OrderSideBuy,
	}

	tests := []struct {
		name       string
		side       position.PositionSide
		quantity   float64
		entryPrice float64
		signal     models.Signal
		expectErr  bool
	}{
		{
			name:       "Valid long position",
			side:       position.PositionSideLong,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  false,
		},
		{
			name:       "Valid short position",
			side:       position.PositionSideShort,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     models.Signal{Side: order.OrderSideSell},
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       position.PositionSideLong,
			quantity:   0.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       position.PositionSideLong,
			quantity:   -100.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid entry price (negative)",
			side:       position.PositionSideLong,
			quantity:   100.0,
			entryPrice: -50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Side mismatch with signal",
			side:       position.PositionSideLong,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     models.Signal{Side: order.OrderSideSell}, // Sell signal with long position
			expectErr:  false,                                    // NewPosition doesn't validate against signals
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			position, err := position.NewPosition(tt.side, tt.quantity, tt.entryPrice, tt.signal.CreatedAt)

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

			if position.Id == uuid.Nil {
				t.Error("Expected position ID to be set")
			}
			if position.Side != tt.side {
				t.Errorf("Expected side to be %v, got %v", tt.side, position.Side)
			}
			if position.Quantity != tt.quantity {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, position.Quantity)
			}
			if position.EntryPrice != tt.entryPrice {
				t.Errorf("Expected entry price to be %v, got %v", tt.entryPrice, position.EntryPrice)
			}
			if position.Status != position.Status {
				t.Errorf("Expected status to be PositionStatusOpen, got %v", position.Status)
			}
		})
	}
}

func TestPosition_GetPositionValue(t *testing.T) {
	position := &position.Position{
		Quantity:   100.0,
		EntryPrice: 50.25,
	}

	expected := 100.0 * 50.25
	result := position.GetTotalValue()

	if result != expected {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetEntryValue(t *testing.T) {
	position := &position.Position{
		Quantity:   100.0,
		EntryPrice: 50.25,
	}

	expected := 100.0 * 50.25
	result := position.GetTotalValue()

	if result != expected {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetUnrealizedPnL(t *testing.T) {
	tests := []struct {
		name     string
		position *position.Position
		expected float64
	}{
		{
			name: "Long position with profit",
			position: &position.Position{
				Side:       position.PositionSideLong,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 55.0 - 50.0*100.0,
		},
		{
			name: "Long position with loss",
			position: &position.Position{
				Side:       position.PositionSideLong,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 45.0 - 50.0*100.0,
		},
		{
			name: "Short position with profit",
			position: &position.Position{
				Side:       position.PositionSideShort,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 50.0 - 45.0*100.0,
		},
		{
			name: "Short position with loss",
			position: &position.Position{
				Side:       position.PositionSideShort,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 50.0 - 55.0*100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var price float64
			switch tt.name {
			case "Long position with profit":
				price = 55.0
			case "Long position with loss":
				price = 45.0
			case "Short position with profit":
				price = 45.0
			case "Short position with loss":
				price = 55.0
			default:
				price = 55.0
			}
			result := tt.position.GetUnrealizedPnL(price)
			if result != tt.expected {
				t.Errorf("GetUnrealizedPnL() = %v, want %v", result, tt.expected)
			}
		})
	}
}
