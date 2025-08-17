package models

import (
	"fmt"
	"sync"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Position represents an active trading position in a single instrument.
type Position struct {
	// ID is the globally unique identifier for this position.
	// It's required, non-empty, and immutable.
	ID string `json:"id" validate:"required"`

	// Side indicates whether this is a long (PositionSideLong) or
	// short (PositionSideShort) position.
	// This field is required and set at creation.
	Side PositionSide `json:"side" validate:"required"`

	// Quantity is the net number of units held.
	// Positive for long, positive for "units sold" when short.
	// When zero, the position is closed.
	Quantity decimal.Decimal `json:"quantity" validate:"required"`

	// EntryPrice is the weighted average price of all opening trades.
	// Used as the P&L baseline.
	EntryPrice decimal.Decimal `json:"entry_price" validate:"gte=0"`

	// CurrentPrice is the most recent market price used for real-time P&L.
	// Updated via UpdateCurrentPrice.
	CurrentPrice decimal.Decimal `json:"current_price" validate:"gte=0"`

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
	StopLoss *decimal.Decimal `json:"stop_loss,omitempty" validate:"omitempty,gte=0"`

	// TakeProfit is an optional take-profit trigger price.
	// If set, must satisfy:
	//   - long: TakeProfit > EntryPrice
	//   - short: 0 ≤ TakeProfit < EntryPrice
	TakeProfit *decimal.Decimal `json:"take_profit,omitempty" validate:"omitempty,gte=0"`

	// CreatedAt is the UTC timestamp when the position was opened.
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the UTC timestamp of the last mutation.
	UpdatedAt time.Time `json:"updated_at"`

	// mu guards all mutable fields for concurrent access.
	mu sync.RWMutex `json:"-"`
}

// NewPosition constructs a fresh Position.
func NewPosition(side PositionSide, quantity decimal.Decimal, entryPrice decimal.Decimal, signal Signal) (*Position, error) {
	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: quantity must be positive", pkg.ErrInvalidPosition)
	}
	if entryPrice.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("%w: entry price cannot be negative", pkg.ErrInvalidPosition)
	}
	if !signal.IsActionable() {
		return nil, fmt.Errorf("%w: signal must be Buy or Sell", pkg.ErrInvalidPosition)
	}
	expectedSide := signal.GetPositionSide()
	if side != expectedSide {
		return nil, fmt.Errorf("%w: side %v ≠ signal side %v", pkg.ErrInvalidPosition, side, expectedSide)
	}

	now := time.Now().UTC()
	p := &Position{
		ID:           fmt.Sprintf("position_%s", uuid.NewString()),
		Side:         side,
		Quantity:     quantity,
		EntryPrice:   entryPrice,
		CurrentPrice: entryPrice,
		Signal:       signal,
		Status:       PositionStatusOpen,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	return p, nil
}

// GetPositionValue returns Quantity * CurrentPrice (thread-safe).
func (p *Position) GetPositionValue() decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Quantity.Mul(p.CurrentPrice)
}

// GetEntryValue returns Quantity * EntryPrice (thread-safe).
func (p *Position) GetEntryValue() decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Quantity.Mul(p.EntryPrice)
}

// GetUnrealizedPnL returns the unrealized profit/loss (thread-safe).
// For long positions: (CurrentPrice - EntryPrice) * Quantity
// For short positions: (EntryPrice - CurrentPrice) * Quantity
func (p *Position) GetUnrealizedPnL() decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.Side == PositionSideLong {
		return p.CurrentPrice.Sub(p.EntryPrice).Mul(p.Quantity)
	}
	return p.EntryPrice.Sub(p.CurrentPrice).Mul(p.Quantity)
}

// GetPnL returns the realized profit/loss (thread-safe).
func (p *Position) GetPnL() decimal.Decimal {
	return p.GetUnrealizedPnL()
}

// UpdateCurrentPrice updates the current price and checks for stop-loss/take-profit triggers.
// Returns true if stop-loss or take-profit was hit, false otherwise.
func (p *Position) UpdateCurrentPrice(price decimal.Decimal) (stopLossHit, takeProfitHit bool, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if price.LessThan(decimal.Zero) {
		return false, false, fmt.Errorf("price cannot be negative")
	}

	p.CurrentPrice = price
	p.UpdatedAt = time.Now().UTC()

	// Check stop-loss trigger
	if p.StopLoss != nil {
		if p.Side == PositionSideLong && price.LessThanOrEqual(*p.StopLoss) {
			stopLossHit = true
		} else if p.Side == PositionSideShort && price.GreaterThanOrEqual(*p.StopLoss) {
			stopLossHit = true
		}
	}

	// Check take-profit trigger
	if p.TakeProfit != nil {
		if p.Side == PositionSideLong && price.GreaterThanOrEqual(*p.TakeProfit) {
			takeProfitHit = true
		} else if p.Side == PositionSideShort && price.LessThanOrEqual(*p.TakeProfit) {
			takeProfitHit = true
		}
	}

	return stopLossHit, takeProfitHit, nil
}

// AddQuantity increases the position size and updates the weighted average entry price.
// For long positions: positive delta increases quantity
// For short positions: positive delta increases quantity (units sold)
func (p *Position) AddQuantity(deltaQty decimal.Decimal, price decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status == PositionStatusClosed {
		return fmt.Errorf("cannot add quantity to closed position")
	}
	if deltaQty.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("quantity must be positive")
	}
	if price.LessThan(decimal.Zero) {
		return fmt.Errorf("price cannot be negative")
	}

	// Update weighted average entry price
	totalValue := p.Quantity.Mul(p.EntryPrice).Add(deltaQty.Mul(price))
	p.Quantity = p.Quantity.Add(deltaQty)
	p.EntryPrice = totalValue.Div(p.Quantity)
	p.CurrentPrice = price
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// ReduceQuantity decreases the position size.
// For long positions: positive delta decreases quantity
// For short positions: positive delta decreases quantity (units bought back)
func (p *Position) ReduceQuantity(delta decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if delta.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("delta must be positive")
	}
	if delta.GreaterThan(p.Quantity) {
		return fmt.Errorf("delta exceeds position quantity")
	}

	p.Quantity = p.Quantity.Sub(delta)
	p.UpdatedAt = time.Now().UTC()

	// Update status based on remaining quantity
	if p.Quantity.Equal(decimal.Zero) {
		p.Status = PositionStatusClosed
	} else {
		p.Status = PositionStatusPartiallyClosed
	}

	return nil
}

// ClosePosition sets the position quantity to zero and status to closed.
func (p *Position) ClosePosition() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.Quantity = decimal.Zero
	p.Status = PositionStatusClosed
	p.UpdatedAt = time.Now().UTC()

	return nil
}

// IsOpen returns true if the position is open (has quantity > 0).
func (p *Position) IsOpen() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status == PositionStatusOpen && p.Quantity.GreaterThan(decimal.Zero)
}

// IsPartiallyClosed returns true if the position is partially closed.
func (p *Position) IsPartiallyClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status == PositionStatusPartiallyClosed
}

// IsClosed returns true if the position is closed (quantity = 0).
func (p *Position) IsClosed() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.Status == PositionStatusClosed || p.Quantity.Equal(decimal.Zero)
}

// SetStopLoss sets the stop-loss price with validation.
func (p *Position) SetStopLoss(price decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status == PositionStatusClosed {
		return fmt.Errorf("cannot set stop-loss for closed position")
	}
	if price.LessThan(decimal.Zero) {
		return fmt.Errorf("%w: stop-loss price cannot be negative", pkg.ErrInvalidStopLoss)
	}

	if p.Side == PositionSideLong {
		if price.GreaterThanOrEqual(p.EntryPrice) {
			return fmt.Errorf("%w: long position stop-loss must be below entry price", pkg.ErrInvalidStopLoss)
		}
	} else if p.Side == PositionSideShort {
		if price.LessThanOrEqual(p.EntryPrice) {
			return fmt.Errorf("%w: short position stop-loss must be above entry price", pkg.ErrInvalidStopLoss)
		}
	}

	p.StopLoss = &price
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// SetTakeProfit sets the take-profit price with validation.
func (p *Position) SetTakeProfit(price decimal.Decimal) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.Status == PositionStatusClosed {
		return fmt.Errorf("cannot set take-profit for closed position")
	}
	if price.LessThan(decimal.Zero) {
		return fmt.Errorf("%w: take-profit price cannot be negative", pkg.ErrInvalidTakeProfit)
	}

	if p.Side == PositionSideLong {
		if price.LessThanOrEqual(p.EntryPrice) {
			return fmt.Errorf("%w: long position take-profit must be above entry price", pkg.ErrInvalidTakeProfit)
		}
	} else if p.Side == PositionSideShort {
		if price.GreaterThanOrEqual(p.EntryPrice) {
			return fmt.Errorf("%w: short position take-profit must be below entry price", pkg.ErrInvalidTakeProfit)
		}
	}

	p.TakeProfit = &price
	p.UpdatedAt = time.Now().UTC()
	return nil
}

// GetRiskRewardRatio returns the risk/reward ratio based on stop-loss and take-profit levels.
// Returns 0 if either stop-loss or take-profit is not set.
func (p *Position) GetRiskRewardRatio() decimal.Decimal {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.StopLoss == nil || p.TakeProfit == nil {
		return decimal.Zero
	}

	var risk, reward decimal.Decimal

	if p.Side == PositionSideLong {
		risk = p.EntryPrice.Sub(*p.StopLoss)
		reward = p.TakeProfit.Sub(p.EntryPrice)
	} else {
		risk = p.StopLoss.Sub(p.EntryPrice)
		reward = p.EntryPrice.Sub(*p.TakeProfit)
	}

	if risk.Equal(decimal.Zero) {
		return decimal.Zero
	}

	return reward.Div(risk)
}

// GetOrderSide returns the order side needed to open this position.
func (p *Position) GetOrderSide() OrderSide {
	if p.Side == PositionSideLong {
		return OrderSideBuy
	}
	return OrderSideSell
}

// GetOppositeOrderSide returns the order side needed to close this position.
func (p *Position) GetOppositeOrderSide() OrderSide {
	if p.Side == PositionSideLong {
		return OrderSideSell
	}
	return OrderSideBuy
}

// IsLong returns true if the position is long.
func (p *Position) IsLong() bool {
	return p.Side == PositionSideLong
}

// IsShort returns true if the position is short.
func (p *Position) IsShort() bool {
	return p.Side == PositionSideShort
}

// String returns a string representation of the position.
func (p *Position) String() string {
	return fmt.Sprintf("Position{ID: %s, Side: %v, Quantity: %s, EntryPrice: %s, CurrentPrice: %s}",
		p.ID, p.Side, p.Quantity.String(), p.EntryPrice.String(), p.CurrentPrice.String())
}
