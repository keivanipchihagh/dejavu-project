package models

import (
	"fmt"
	"time"
)

// Position represents a trading position with all its associated metadata
type Position struct {
	ID            string       `json:"id" validate:"required"`
	Symbol        string       `json:"symbol" validate:"required"`
	Side          PositionSide `json:"side" validate:"required"`
	Quantity      int64        `json:"quantity" validate:"required"`
	EntryPrice    float64      `json:"entry_price" validate:"gte=0"`
	CurrentPrice  float64      `json:"current_price" validate:"gte=0"`
	Strategy      Strategy     `json:"strategy" validate:"required"`
	PnL           float64      `json:"pnl"`
	PnLPercentage float64      `json:"pnl_percentage"`
	CreatedAt     time.Time    `json:"created_at"`
	UpdatedAt     time.Time    `json:"updated_at"`
}

// NewPosition creates a new Position with default values
func NewPosition(symbol string, side PositionSide, quantity int64, entryPrice float64, strategy Strategy) *Position {
	now := time.Now()
	return &Position{
		Symbol:       symbol,
		Side:         side,
		Quantity:     quantity,
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		Strategy:     strategy,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// Validate performs validation on the position
func (p *Position) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("position ID is required")
	}

	if p.Symbol == "" {
		return fmt.Errorf("symbol is required")
	}

	if !p.Side.IsValid() {
		return fmt.Errorf("invalid position side")
	}

	if p.Quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}

	if p.EntryPrice < 0 {
		return fmt.Errorf("entry price cannot be negative")
	}

	if p.CurrentPrice < 0 {
		return fmt.Errorf("current price cannot be negative")
	}

	if err := p.Strategy.Validate(); err != nil {
		return fmt.Errorf("invalid strategy: %w", err)
	}

	return nil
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
