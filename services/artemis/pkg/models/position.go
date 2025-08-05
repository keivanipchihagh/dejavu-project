package models

import (
	"fmt"
	"time"

	"sync"

	"github.com/google/uuid"
)

// Position represents an active trading position in a specific financial instrument.
// A position is created when opening trades are executed and tracks the cumulative
// exposure, profit/loss, and current status of holdings in a particular symbol.
// Positions are updated as trades are executed and market prices change.
type Position struct {
	// ID is the unique identifier for this position.
	// This field is required and must be a non-empty string.
	// Each position gets its own unique ID for tracking and reference.
	ID string `json:"id" validate:"required"`

	// Side indicates whether this is a long (buy) or short (sell) position.
	// This field is required and must be a valid PositionSide value.
	// Long positions profit when price increases, short positions profit when price decreases.
	Side PositionSide `json:"side" validate:"required"`

	// Quantity is the number of shares/units currently held in this position.
	// This field is required and represents the net quantity after all trades.
	// For long positions, this is positive; for short positions, this represents
	// the number of units sold short. Quantity can be 0 if position is closed.
	Quantity float64 `json:"quantity" validate:"required"`

	// EntryPrice is the average price at which the position was established.
	// Must be greater than or equal to 0. This is calculated as the weighted average
	// of all opening trades that contributed to building this position.
	// Used as the baseline for profit/loss calculations.
	EntryPrice float64 `json:"entry_price" validate:"gte=0"`

	// CurrentPrice is the current market price of the instrument.
	// Must be greater than or equal to 0. This is typically the last traded price
	// or current bid/ask price used for real-time P&L calculations.
	// Updated frequently as market data is received.
	CurrentPrice float64 `json:"current_price" validate:"gte=0"`

	// Signal contains the original signal that generated this position.
	// This field is required and provides context for why this position was opened.
	// The signal is used for tracking and analysis, but not for updating the position.
	Signal Signal `json:"signal" validate:"required"`

	// Status represents the current status of the position
	Status PositionStatus `json:"status" validate:"required"`

	// StopLoss is the stop loss price for this position (optional)
	StopLoss *float64 `json:"stop_loss,omitempty" validate:"omitempty,gte=0"`

	// TakeProfit is the take profit price for this position (optional)
	TakeProfit *float64 `json:"take_profit,omitempty" validate:"omitempty,gte=0"`

	// MaxDrawdown tracks the maximum drawdown this position has experienced
	MaxDrawdown float64 `json:"max_drawdown"`

	// PeakValue tracks the highest value this position has reached
	PeakValue float64 `json:"peak_value"`

	// RealizedPnL tracks the realized profit/loss from closed portions
	RealizedPnL float64 `json:"realized_pnl"`

	// CreatedAt is the timestamp when this position was first opened.
	// This field is automatically set when the first trade creates the position.
	// Represents the time the position was established, not individual trade times.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the timestamp of the last modification to this position.
	// This field is updated whenever the position changes due to:
	// - New trades that increase/decrease the position
	// - Price updates that change PnL calculations
	// - Any other position parameter modifications
	UpdatedAt time.Time `json:"updated_at"`

	// mutex for thread safety
	mu sync.RWMutex `json:"-"`
}

// NewPosition creates a new Position with default values
func NewPosition(side PositionSide, quantity float64, entryPrice float64, signal Signal) (*Position, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be positive")
	}
	if entryPrice < 0 {
		return nil, fmt.Errorf("entry price cannot be negative")
	}
	if !signal.IsActionable() {
		return nil, fmt.Errorf("signal must be actionable")
	}

	// Validate signal type matches position side
	expectedSide := signal.GetPositionSide()
	if side != expectedSide {
		return nil, fmt.Errorf("position side %v does not match signal type %v", side, signal.Type)
	}

	now := time.Now()
	return &Position{
		ID:           generatePositionID(),
		Side:         side,
		Quantity:     quantity,
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		Signal:       signal,
		Status:       PositionStatusOpen,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// generatePositionID generates a unique position ID
func generatePositionID() string {
	return fmt.Sprintf("position_%s", uuid.NewString())
}

// GetPositionValue calculates the current value of the position
func (p *Position) GetPositionValue() float64 {
	return float64(p.Quantity) * p.CurrentPrice
}

// GetEntryValue calculates the entry value of the position
func (p *Position) GetEntryValue() float64 {
	return float64(p.Quantity) * p.EntryPrice
}

// UpdateCurrentPrice updates the current price and recalculates P&L
func (p *Position) UpdateCurrentPrice(currentPrice float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if currentPrice < 0 {
		return fmt.Errorf("current price cannot be negative")
	}
	if p.IsClosed() {
		return fmt.Errorf("cannot update price for closed position")
	}

	p.CurrentPrice = currentPrice
	p.updateDrawdown()
	p.UpdatedAt = time.Now()
	return nil
}

// UnrealizedPnL returns the current unrealized profit/loss of the position
func (p *Position) UnrealizedPnL() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.calculateUnrealizedPnL()
}

// TotalPnL returns the total profit/loss (realized + unrealized)
func (p *Position) TotalPnL() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	unrealizedPnL := p.calculateUnrealizedPnL()
	return p.RealizedPnL + unrealizedPnL
}

// PnLPercent returns the profit/loss percentage of the position
func (p *Position) PnLPercent() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	entryValue := p.Quantity * p.EntryPrice
	if entryValue <= 0 {
		return 0
	}

	unrealizedPnL := p.calculateUnrealizedPnL()
	return (unrealizedPnL / entryValue) * 100
}

// calculateUnrealizedPnL calculates the unrealized PnL for the position
// This method should only be called from methods that already hold the lock
func (p *Position) calculateUnrealizedPnL() float64 {
	if p.Side == PositionSideLong {
		return (p.CurrentPrice - p.EntryPrice) * p.Quantity
	}
	return (p.EntryPrice - p.CurrentPrice) * p.Quantity
}

// updateDrawdown updates the drawdown and peak value for the position
// This method should only be called from methods that already hold the lock
func (p *Position) updateDrawdown() {
	currentValue := p.Quantity * p.CurrentPrice
	if currentValue > p.PeakValue {
		p.PeakValue = currentValue
	}

	if p.PeakValue > 0 {
		drawdown := (p.PeakValue - currentValue) / p.PeakValue
		if drawdown > p.MaxDrawdown {
			p.MaxDrawdown = drawdown
		}
	}
}

// IsLong returns true if the position is long
func (p *Position) IsLong() bool {
	return p.Side == PositionSideLong
}

// IsShort returns true if the position is short
func (p *Position) IsShort() bool {
	return p.Side == PositionSideShort
}

// IsProfitable returns true if the position is profitable
func (p *Position) IsProfitable() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.calculateUnrealizedPnL() > 0
}

// IsLoss returns true if the position is at a loss
func (p *Position) IsLoss() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.calculateUnrealizedPnL() < 0
}

// IsBreakEven returns true if the position is at break-even
func (p *Position) IsBreakEven() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.calculateUnrealizedPnL() == 0
}

// AddQuantity adds quantity to the position and recalculates entry price
// This method is used for averaging down/up positions of the same side
func (p *Position) AddQuantity(quantity float64, price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if quantity <= 0 {
		return fmt.Errorf("quantity must be positive")
	}
	if price < 0 {
		return fmt.Errorf("price must be non-negative")
	}
	if p.IsClosed() {
		return fmt.Errorf("cannot add quantity to closed position")
	}

	totalValue := p.GetEntryValue() + (quantity * price)
	totalQuantity := p.Quantity + quantity

	if totalQuantity > 0 {
		p.EntryPrice = totalValue / float64(totalQuantity)
	}

	p.Quantity = totalQuantity
	p.UpdatedAt = time.Now()
	return nil
}

// ReduceQuantity reduces quantity from the position
func (p *Position) ReduceQuantity(quantity float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if quantity <= 0 {
		return fmt.Errorf("quantity must be positive")
	}

	if quantity > p.Quantity {
		return fmt.Errorf("cannot reduce more quantity than available")
	}

	// Calculate realized PnL for the reduced quantity
	reducedValue := quantity * p.CurrentPrice
	entryValue := quantity * p.EntryPrice

	var realizedPnL float64
	if p.Side == PositionSideLong {
		realizedPnL = reducedValue - entryValue
	} else {
		realizedPnL = entryValue - reducedValue
	}

	// Update realized PnL
	p.RealizedPnL += realizedPnL

	p.Quantity -= quantity

	if p.Quantity == 0 {
		p.Status = PositionStatusClosed
	} else {
		p.Status = PositionStatusPartiallyClosed
	}

	p.UpdatedAt = time.Now()
	return nil
}

// ClosePosition closes the position by setting quantity to 0
func (p *Position) ClosePosition() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.IsClosed() {
		return fmt.Errorf("position is already closed")
	}

	// Calculate final realized PnL if position has quantity
	if p.Quantity > 0 {
		reducedValue := p.Quantity * p.CurrentPrice
		entryValue := p.Quantity * p.EntryPrice

		var realizedPnL float64
		if p.Side == PositionSideLong {
			realizedPnL = reducedValue - entryValue
		} else {
			realizedPnL = entryValue - reducedValue
		}

		p.RealizedPnL += realizedPnL
	}

	p.Quantity = 0
	p.Status = PositionStatusClosed
	p.UpdatedAt = time.Now()
	return nil
}

// IsClosed returns true if the position is closed (quantity = 0)
func (p *Position) IsClosed() bool {
	return p.Status == PositionStatusClosed
}

// IsOpen returns true if the position is open
func (p *Position) IsOpen() bool {
	return p.Status == PositionStatusOpen
}

// IsPartiallyClosed returns true if the position is partially closed
func (p *Position) IsPartiallyClosed() bool {
	return p.Status == PositionStatusPartiallyClosed
}

// SetStopLoss sets the stop loss price for the position
func (p *Position) SetStopLoss(price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if price < 0 {
		return fmt.Errorf("stop loss price cannot be negative")
	}
	p.StopLoss = &price
	p.UpdatedAt = time.Now()
	return nil
}

// SetTakeProfit sets the take profit price for the position
func (p *Position) SetTakeProfit(price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if price < 0 {
		return fmt.Errorf("take profit price cannot be negative")
	}
	p.TakeProfit = &price
	p.UpdatedAt = time.Now()
	return nil
}

// GetDrawdown returns the current drawdown of the position
func (p *Position) GetDrawdown() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.PeakValue == 0 {
		return 0
	}
	currentValue := p.Quantity * p.CurrentPrice
	return (p.PeakValue - currentValue) / p.PeakValue
}

// GetRiskRewardRatio returns the risk-reward ratio of the position
func (p *Position) GetRiskRewardRatio() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.TakeProfit == nil || p.StopLoss == nil {
		return 0
	}

	risk := p.EntryPrice - *p.StopLoss
	reward := *p.TakeProfit - p.EntryPrice

	if risk == 0 {
		return 0
	}
	return reward / risk
}

// GetSignalType returns the signal type that generated this position
func (p *Position) GetSignalType() SignalType {
	return p.Signal.Type
}

// GetOrderSide returns the order side that corresponds to this position side
func (p *Position) GetOrderSide() OrderSide {
	if p.IsLong() {
		return OrderSideBuy
	}
	return OrderSideSell
}

// GetOppositeOrderSide returns the opposite order side for closing this position
func (p *Position) GetOppositeOrderSide() OrderSide {
	if p.IsLong() {
		return OrderSideSell
	}
	return OrderSideBuy
}

// String returns a string representation of the position
func (p *Position) String() string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	unrealizedPnL := p.calculateUnrealizedPnL()

	return fmt.Sprintf("Position{ID: %s, Side: %v, Quantity: %.8f, EntryPrice: %.8f, CurrentPrice: %.8f, PnL: %.8f}",
		p.ID, p.Side, p.Quantity, p.EntryPrice, p.CurrentPrice, unrealizedPnL)
}
