package models

import (
	"fmt"
	"time"
)

// PositionSide represents the side of a position (long or short)
type PositionSide int

const (
	// PositionSideLong represents a long position
	PositionSideLong PositionSide = iota
	// PositionSideShort represents a short position
	PositionSideShort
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

	// PnL represents the current unrealized profit and loss in dollar terms.
	// Calculated as: (CurrentPrice - EntryPrice) * Quantity * direction
	// where direction is +1 for long positions and -1 for short positions.
	// Positive values indicate profit, negative values indicate loss.
	// This value changes in real-time as CurrentPrice updates.
	PnL float64 `json:"pnl"`

	// PnLPercentage represents the current unrealized profit and loss as a percentage.
	// Calculated as: (PnL / (EntryPrice * Quantity)) * 100
	// Expressed as a percentage (e.g., 15.5 means 15.5% profit).
	// This provides a normalized view of performance relative to the initial investment.
	PnLPercentage float64 `json:"pnl_percentage"`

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
}

// NewPosition creates a new Position with default values
func NewPosition(side PositionSide, quantity float64, entryPrice float64, signal Signal) *Position {
	now := time.Now()
	return &Position{
		ID:           generatePositionID(),
		Side:         side,
		Quantity:     quantity,
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		Signal:       signal,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// generatePositionID generates a unique position ID
func generatePositionID() string {
	return fmt.Sprintf("position_%d", time.Now().UnixNano())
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
func (p *Position) UpdateCurrentPrice(currentPrice float64) {
	p.CurrentPrice = currentPrice
	p.calculatePnL()
	p.UpdatedAt = time.Now()
}

// calculatePnL calculates the profit/loss for the position
func (p *Position) calculatePnL() {
	entryValue := p.GetEntryValue()
	currentValue := p.GetPositionValue()

	if p.Side == PositionSideLong {
		p.PnL = currentValue - entryValue
	} else {
		p.PnL = entryValue - currentValue
	}

	if entryValue > 0 {
		p.PnLPercentage = (p.PnL / entryValue) * 100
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
	return p.PnL > 0
}

// IsLoss returns true if the position is at a loss
func (p *Position) IsLoss() bool {
	return p.PnL < 0
}

// IsBreakEven returns true if the position is at break-even
func (p *Position) IsBreakEven() bool {
	return p.PnL == 0
}

// AddQuantity adds quantity to the position and recalculates entry price
func (p *Position) AddQuantity(quantity float64, price float64) {
	if quantity <= 0 {
		return
	}

	totalValue := p.GetEntryValue() + (float64(quantity) * price)
	totalQuantity := p.Quantity + quantity

	if totalQuantity > 0 {
		p.EntryPrice = totalValue / float64(totalQuantity)
	}

	p.Quantity = totalQuantity
	p.UpdatedAt = time.Now()
}

// ReduceQuantity reduces quantity from the position
func (p *Position) ReduceQuantity(quantity float64) error {
	if quantity <= 0 {
		return fmt.Errorf("quantity must be positive")
	}

	if quantity > p.Quantity {
		return fmt.Errorf("cannot reduce more quantity than available")
	}

	p.Quantity -= quantity
	p.UpdatedAt = time.Now()
	return nil
}

// ClosePosition closes the position by setting quantity to 0
func (p *Position) ClosePosition() {
	p.Quantity = 0
	p.UpdatedAt = time.Now()
}

// IsClosed returns true if the position is closed (quantity = 0)
func (p *Position) IsClosed() bool {
	return p.Quantity == 0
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
	return fmt.Sprintf("Position{ID: %s, Side: %v, Quantity: %d, EntryPrice: %.8f, CurrentPrice: %.8f, PnL: %.8f}",
		p.ID, p.Side, p.Quantity, p.EntryPrice, p.CurrentPrice, p.PnL)
}

// IsLong returns true if the position side is long
func (ps PositionSide) IsLong() bool {
	return ps == PositionSideLong
}

// IsShort returns true if the position side is short
func (ps PositionSide) IsShort() bool {
	return ps == PositionSideShort
}

// GetOpposite returns the opposite position side
func (ps PositionSide) GetOpposite() PositionSide {
	if ps == PositionSideLong {
		return PositionSideShort
	}
	return PositionSideLong
}

// GetOrderSide returns the corresponding order side
func (ps PositionSide) GetOrderSide() OrderSide {
	if ps == PositionSideLong {
		return OrderSideBuy
	}
	return OrderSideSell
}
