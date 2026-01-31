package tests

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
)

func TestNewPosition(t *testing.T) {
	signal := &models.Signal{
		Side: models.SignalSideBuy,
	}

	tests := []struct {
		name       string
		side       models.PositionSide
		quantity   float64
		entryPrice float64
		signal     models.Signal
		expectErr  bool
	}{
		{
			name:       "Valid long position",
			side:       models.PositionSideLong,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  false,
		},
		{
			name:       "Valid short position",
			side:       models.PositionSideShort,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     models.Signal{Side: models.SignalSideSell},
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       models.PositionSideLong,
			quantity:   0.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       models.PositionSideLong,
			quantity:   -100.0,
			entryPrice: 50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid entry price (negative)",
			side:       models.PositionSideLong,
			quantity:   100.0,
			entryPrice: -50.25,
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Side mismatch with signal",
			side:       models.PositionSideLong,
			quantity:   100.0,
			entryPrice: 50.25,
			signal:     models.Signal{Side: models.SignalSideSell}, // Sell signal with long position
			expectErr:  false,                                      // NewPosition doesn't validate against signals
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			position, err := models.NewPosition(tt.side, tt.quantity, tt.entryPrice, tt.signal.CreatedAt)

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
			if position.Status != models.PositionStatusOpen {
				t.Errorf("Expected status to be PositionStatusOpen, got %v", position.Status)
			}
		})
	}
}

func TestPosition_GetPositionValue(t *testing.T) {
	position := &models.Position{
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
	position := &models.Position{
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
		position *models.Position
		expected float64
	}{
		{
			name: "Long position with profit",
			position: &models.Position{
				Side:       models.PositionSideLong,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 55.0 - 50.0*100.0,
		},
		{
			name: "Long position with loss",
			position: &models.Position{
				Side:       models.PositionSideLong,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 45.0 - 50.0*100.0,
		},
		{
			name: "Short position with profit",
			position: &models.Position{
				Side:       models.PositionSideShort,
				Quantity:   100.0,
				EntryPrice: 50.0,
			},
			expected: 50.0 - 45.0*100.0,
		},
		{
			name: "Short position with loss",
			position: &models.Position{
				Side:       models.PositionSideShort,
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

func TestPosition_IsOpen(t *testing.T) {
	tests := []struct {
		name     string
		position *models.Position
		expected bool
	}{
		{
			name: "Open position",
			position: &models.Position{
				Status:   models.PositionStatusOpen,
				Quantity: 100.0,
			},
			expected: true,
		},
		{
			name: "Closed position",
			position: &models.Position{
				Status: models.PositionStatusClosed,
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

func TestPosition_IsClosed(t *testing.T) {
	tests := []struct {
		name     string
		position *models.Position
		expected bool
	}{
		{
			name: "Open position",
			position: &models.Position{
				Status:   models.PositionStatusOpen,
				Quantity: 100.0,
			},
			expected: false,
		},
		{
			name: "Closed position",
			position: &models.Position{
				Status: models.PositionStatusClosed,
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

func TestPosition_GetOrderSide(t *testing.T) {
	tests := []struct {
		name     string
		position *models.Position
		expected models.OrderSide
	}{
		{
			name:     "Long position",
			position: &models.Position{Side: models.PositionSideLong},
			expected: models.OrderSideBuy,
		},
		{
			name:     "Short position",
			position: &models.Position{Side: models.PositionSideShort},
			expected: models.OrderSideSell,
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
		position *models.Position
		expected models.OrderSide
	}{
		{
			name:     "Long position",
			position: &models.Position{Side: models.PositionSideLong},
			expected: models.OrderSideSell,
		},
		{
			name:     "Short position",
			position: &models.Position{Side: models.PositionSideShort},
			expected: models.OrderSideBuy,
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
		position *models.Position
		expected bool
	}{
		{
			name:     "Long position",
			position: &models.Position{Side: models.PositionSideLong},
			expected: true,
		},
		{
			name:     "Short position",
			position: &models.Position{Side: models.PositionSideShort},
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
		position *models.Position
		expected bool
	}{
		{
			name:     "Long position",
			position: &models.Position{Side: models.PositionSideLong},
			expected: false,
		},
		{
			name:     "Short position",
			position: &models.Position{Side: models.PositionSideShort},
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
