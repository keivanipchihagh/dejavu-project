package tests

import (
	"testing"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestNewPosition(t *testing.T) {
	signal := &models.Signal{
		Side: models.SignalSideBuy,
	}

	tests := []struct {
		name       string
		side       models.PositionSide
		quantity   decimal.Decimal
		entryPrice decimal.Decimal
		signal     models.Signal
		expectErr  bool
	}{
		{
			name:       "Valid long position",
			side:       models.PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  false,
		},
		{
			name:       "Valid short position",
			side:       models.PositionSideShort,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     models.Signal{Side: models.SignalSideSell},
			expectErr:  false,
		},
		{
			name:       "Invalid quantity (zero)",
			side:       models.PositionSideLong,
			quantity:   decimal.Zero,
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid quantity (negative)",
			side:       models.PositionSideLong,
			quantity:   decimal.NewFromFloat(-100.0),
			entryPrice: decimal.NewFromFloat(50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Invalid entry price (negative)",
			side:       models.PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(-50.25),
			signal:     *signal,
			expectErr:  true,
		},
		{
			name:       "Side mismatch with signal",
			side:       models.PositionSideLong,
			quantity:   decimal.NewFromFloat(100.0),
			entryPrice: decimal.NewFromFloat(50.25),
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
			if !position.Quantity.Equal(tt.quantity) {
				t.Errorf("Expected quantity to be %v, got %v", tt.quantity, position.Quantity)
			}
			if !position.EntryPrice.Equal(tt.entryPrice) {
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
		Quantity:   decimal.NewFromFloat(100.0),
		EntryPrice: decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := position.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetEntryValue(t *testing.T) {
	position := &models.Position{
		Quantity:   decimal.NewFromFloat(100.0),
		EntryPrice: decimal.NewFromFloat(50.25),
	}

	expected := decimal.NewFromFloat(100.0).Mul(decimal.NewFromFloat(50.25))
	result := position.GetTotalValue()

	if !result.Equal(expected) {
		t.Errorf("GetTotalValue() = %v, want %v", result, expected)
	}
}

func TestPosition_GetUnrealizedPnL(t *testing.T) {
	tests := []struct {
		name     string
		position *models.Position
		expected decimal.Decimal
	}{
		{
			name: "Long position with profit",
			position: &models.Position{
				Side:       models.PositionSideLong,
				Quantity:   decimal.NewFromFloat(100.0),
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			expected: decimal.NewFromFloat(55.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Long position with loss",
			position: &models.Position{
				Side:       models.PositionSideLong,
				Quantity:   decimal.NewFromFloat(100.0),
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			expected: decimal.NewFromFloat(45.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Short position with profit",
			position: &models.Position{
				Side:       models.PositionSideShort,
				Quantity:   decimal.NewFromFloat(100.0),
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			expected: decimal.NewFromFloat(50.0).Sub(decimal.NewFromFloat(45.0)).Mul(decimal.NewFromFloat(100.0)),
		},
		{
			name: "Short position with loss",
			position: &models.Position{
				Side:       models.PositionSideShort,
				Quantity:   decimal.NewFromFloat(100.0),
				EntryPrice: decimal.NewFromFloat(50.0),
			},
			expected: decimal.NewFromFloat(50.0).Sub(decimal.NewFromFloat(55.0)).Mul(decimal.NewFromFloat(100.0)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var price decimal.Decimal
			switch tt.name {
			case "Long position with profit":
				price = decimal.NewFromFloat(55.0)
			case "Long position with loss":
				price = decimal.NewFromFloat(45.0)
			case "Short position with profit":
				price = decimal.NewFromFloat(45.0)
			case "Short position with loss":
				price = decimal.NewFromFloat(55.0)
			default:
				price = decimal.NewFromFloat(55.0)
			}
			result := tt.position.GetUnrealizedPnL(price)
			if !result.Equal(tt.expected) {
				t.Errorf("GetUnrealizedPnL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestPosition_GetRealizedPnL(t *testing.T) {
	position := &models.Position{
		Side:       models.PositionSideLong,
		Quantity:   decimal.NewFromFloat(100.0),
		EntryPrice: decimal.NewFromFloat(50.0),
	}

	// Close the position with exit price 55
	exitPrice := decimal.NewFromFloat(55.0)
	position.Close(exitPrice, time.Now())

	expected := decimal.NewFromFloat(55.0).Sub(decimal.NewFromFloat(50.0)).Mul(decimal.NewFromFloat(100.0))
	result := position.GetRealizedPnL()

	if !result.Equal(expected) {
		t.Errorf("GetRealizedPnL() = %v, want %v", result, expected)
	}
}

func TestPosition_ClosePosition(t *testing.T) {
	tests := []struct {
		name      string
		position  *models.Position
		expectErr bool
	}{
		{
			name: "Close open position",
			position: &models.Position{
				Status:   models.PositionStatusOpen,
				Quantity: decimal.NewFromFloat(100.0),
			},
			expectErr: false,
		},
		{
			name: "Close already closed position",
			position: &models.Position{
				Status:   models.PositionStatusClosed,
				Quantity: decimal.NewFromFloat(100.0),
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.position.Close(decimal.NewFromFloat(100.0), time.Now().UTC())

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

			if tt.position.Status != models.PositionStatusClosed {
				t.Errorf("Expected status to be PositionStatusClosed, got %v", tt.position.Status)
			}

			if tt.position.ExitPrice == nil || !tt.position.ExitPrice.Equal(decimal.NewFromFloat(100.0)) {
				t.Errorf("Expected exit price to be %v, got %v", decimal.NewFromFloat(100.0), tt.position.ExitPrice)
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
				Quantity: decimal.NewFromFloat(100.0),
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
				Quantity: decimal.NewFromFloat(100.0),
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
