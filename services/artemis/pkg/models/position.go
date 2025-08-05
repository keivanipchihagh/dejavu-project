package models

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Position represents an active trading position in a single instrument.
// It accumulates all fills, tracks P&L, and enforces thread-safe updates.
type Position struct {
	// ID is the globally unique identifier for this position.
	// It’s required, non-empty, and immutable.
	ID string `json:"id" validate:"required"`

	// Side indicates whether this is a long (PositionSideLong) or
	// short (PositionSideShort) position.
	// This field is required and set at creation.
	Side PositionSide `json:"side" validate:"required"`

	// Quantity is the net number of units held.
	// Positive for long, positive for “units sold” when short.
	// When zero, the position is closed.
	Quantity float64 `json:"quantity" validate:"required"`

	// EntryPrice is the weighted average price of all opening trades.
	// Must be ≥ 0. Used as the P&L baseline.
	EntryPrice float64 `json:"entry_price" validate:"gte=0"`

	// CurrentPrice is the most recent market price used for real-time P&L.
	// Must be ≥ 0. Updated via UpdateCurrentPrice.
	CurrentPrice float64 `json:"current_price" validate:"gte=0"`

	// PeakValue is the highest historical value (Quantity * CurrentPrice).
	// It’s initialized to Quantity * EntryPrice and updated on price changes.
	PeakValue float64 `json:"peak_value"`

	// Signal is the trading signal that opened this position.
	// It must be actionable (buy or sell), and determines Side validity.
	Signal Signal `json:"signal" validate:"required"`

	// Status is the current lifecycle stage (Open, PartiallyClosed, Closed).
	// It drives IsOpen/IsClosed checks and is updated on quantity changes.
	Status PositionStatus `json:"status" validate:"required"`

	// StopLoss is an optional stop-loss trigger price.
	// If set, must satisfy:
	//   - long: 0 ≤ StopLoss < EntryPrice
	//   - short: EntryPrice < StopLoss
	StopLoss *float64 `json:"stop_loss,omitempty" validate:"omitempty,gte=0"`

	// TakeProfit is an optional take-profit trigger price.
	// If set, must satisfy:
	//   - long: TakeProfit > EntryPrice
	//   - short: 0 ≤ TakeProfit < EntryPrice
	TakeProfit *float64 `json:"take_profit,omitempty" validate:"omitempty,gte=0"`

	// CreatedAt is the UTC timestamp when the position was opened.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the UTC timestamp of the last mutation.
	UpdatedAt time.Time `json:"updated_at"`

	// mu guards all mutable fields for concurrent access.
	mu sync.RWMutex `json:"-"`
}

var (
	ErrInvalidPosition = errors.New("invalid position")
	ErrClosedPosition  = errors.New("position is closed")
)

// NewPosition constructs a fresh Position.
// It sets ID, Side, Quantity, EntryPrice, CurrentPrice, PeakValue,
// CreatedAt/UpdatedAt to now.UTC(), and Status to Open.
// Validates quantity > 0, entryPrice ≥ 0, actionable signal,
// matching signal↔side, and initializes PeakValue.
func NewPosition(side PositionSide, quantity float64, entryPrice float64, signal Signal) (*Position, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be positive", ErrInvalidPosition)
	}
	if entryPrice < 0 {
		return nil, fmt.Errorf("%w: entry price cannot be negative", ErrInvalidPosition)
	}
	if !signal.IsActionable() {
		return nil, fmt.Errorf("%w: signal must be Buy or Sell", ErrInvalidPosition)
	}
	expectedSide := signal.GetPositionSide()
	if side != expectedSide {
		return nil, fmt.Errorf("%w: side %v ≠ signal side %v", ErrInvalidPosition, side, expectedSide)
	}

	now := time.Now().UTC()
	p := &Position{
		ID:           fmt.Sprintf("position_%s", uuid.NewString()),
		Side:         side,
		Quantity:     quantity,
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		PeakValue:    quantity * entryPrice,
		Signal:       signal,
		Status:       PositionStatusOpen,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return p, nil
}

// GetPositionValue returns Quantity * CurrentPrice (thread-safe).
func (p *Position) GetPositionValue() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Quantity * p.CurrentPrice
}

// GetEntryValue returns Quantity * EntryPrice (thread-safe).
func (p *Position) GetEntryValue() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Quantity * p.EntryPrice
}

// UpdateCurrentPrice updates CurrentPrice, bumps PeakValue if exceeded,
// and sets UpdatedAt to now.UTC(). Returns error if price<0 or closed.
func (p *Position) UpdateCurrentPrice(price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if price < 0 {
		return fmt.Errorf("%w: current price cannot be negative", ErrInvalidPosition)
	}
	if p.Status.IsClosed() {
		return ErrClosedPosition
	}

	p.CurrentPrice = price
	value := p.Quantity * price
	if value > p.PeakValue {
		p.PeakValue = value
	}
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// AddQuantity increases Quantity, recalculates EntryPrice for averaging,
// and updates Status to Open. Panics if closed or invalid inputs.
func (p *Position) AddQuantity(deltaQty, price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status.IsClosed() {
		return ErrClosedPosition
	}
	if deltaQty <= 0 || price < 0 {
		return fmt.Errorf("%w: invalid quantity or price", ErrInvalidPosition)
	}

	origValue := p.EntryPrice * p.Quantity
	newValue := origValue + deltaQty*price
	newQty := p.Quantity + deltaQty
	p.EntryPrice = newValue / newQty
	p.Quantity = newQty
	p.Status = PositionStatusOpen
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// ReduceQuantity decreases Quantity, updates Status to PartiallyClosed
// or Closed, and sets UpdatedAt (thread-safe).
func (p *Position) ReduceQuantity(delta float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status.IsClosed() {
		return ErrClosedPosition
	}
	if delta <= 0 || delta > p.Quantity {
		return fmt.Errorf("%w: invalid reduction amount", ErrInvalidPosition)
	}

	p.Quantity -= delta
	switch {
	case p.Quantity == 0:
		p.Status = PositionStatusClosed
	default:
		p.Status = PositionStatusPartiallyClosed
	}
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// ClosePosition force-closes by zeroing Quantity and setting Status to Closed.
func (p *Position) ClosePosition() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status.IsClosed() {
		return ErrClosedPosition
	}
	p.Quantity = 0
	p.Status = PositionStatusClosed
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// IsOpen reports whether Status == PositionStatusOpen.
func (p *Position) IsOpen() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status.IsOpen()
}

// IsPartiallyClosed reports whether Status == PositionStatusPartiallyClosed.
func (p *Position) IsPartiallyClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status.IsPartiallyClosed()
}

// IsClosed reports whether Status == PositionStatusClosed.
func (p *Position) IsClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status.IsClosed()
}

// SetStopLoss installs a stop-loss level with side-aware validation.
// Must be non-negative and on the correct side of EntryPrice.
func (p *Position) SetStopLoss(price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if price < 0 {
		return fmt.Errorf("%w: stop-loss cannot be negative", ErrInvalidPosition)
	}
	switch p.Side {
	case PositionSideLong:
		if price >= p.EntryPrice {
			return fmt.Errorf("%w: stop-loss must be < entry price for long", ErrInvalidPosition)
		}
	case PositionSideShort:
		if price <= p.EntryPrice {
			return fmt.Errorf("%w: stop-loss must be > entry price for short", ErrInvalidPosition)
		}
	}
	p.StopLoss = &price
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// SetTakeProfit installs a take-profit level with side-aware validation.
func (p *Position) SetTakeProfit(price float64) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if price < 0 {
		return fmt.Errorf("%w: take-profit cannot be negative", ErrInvalidPosition)
	}
	switch p.Side {
	case PositionSideLong:
		if price <= p.EntryPrice {
			return fmt.Errorf("%w: take-profit must be > entry price for long", ErrInvalidPosition)
		}
	case PositionSideShort:
		if price >= p.EntryPrice {
			return fmt.Errorf("%w: take-profit must be < entry price for short", ErrInvalidPosition)
		}
	}
	p.TakeProfit = &price
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// GetRiskRewardRatio computes (reward/risk) with respect to entry,
// taking side into account. Returns 0 if SL or TP unset or zero risk.
func (p *Position) GetRiskRewardRatio() float64 {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.StopLoss == nil || p.TakeProfit == nil {
		return 0
	}
	var risk, reward float64
	switch p.Side {
	case PositionSideLong:
		risk = p.EntryPrice - *p.StopLoss
		reward = *p.TakeProfit - p.EntryPrice
	case PositionSideShort:
		risk = *p.StopLoss - p.EntryPrice
		reward = p.EntryPrice - *p.TakeProfit
	}
	if risk <= 0 {
		return 0
	}
	return reward / risk
}

// GetOrderSide returns the opening OrderSide for this position
// (Buy for long, Sell for short).
func (p *Position) GetOrderSide() OrderSide {
	if p.Side.IsLong() {
		return OrderSideBuy
	}
	return OrderSideSell
}

// GetOppositeOrderSide returns the closing OrderSide
// (Sell for long, Buy for short).
func (p *Position) GetOppositeOrderSide() OrderSide {
	if p.Side.IsLong() {
		return OrderSideSell
	}
	return OrderSideBuy
}

// String returns a concise summary of the position (fields protected by lock).
func (p *Position) String() string {
	return fmt.Sprintf(
		"Position(ID=%s, Side=%v, Qty=%.8f, Entry=%.8f, Curr=%.8f, PnL=%.8f)",
		p.ID, p.Side, p.Quantity, p.EntryPrice, p.CurrentPrice, (p.CurrentPrice-p.EntryPrice)*p.Quantity,
	)
}
