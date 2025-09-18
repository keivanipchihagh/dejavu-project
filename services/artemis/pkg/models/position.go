package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
)

type (
	PositionSide   int
	PositionStatus int
)

const (
	// PositionSideLong indicates a long position, which profits from price rises.
	PositionSideLong PositionSide = iota

	// PositionSideShort indicates a short position, which profits from price falls.
	PositionSideShort
)

// Supported PositionStatus values.
const (
	// PositionStatusOpen indicates the position is fully open and active.
	// An open position may be closed or partially closed later.
	PositionStatusOpen PositionStatus = iota

	// PositionStatusClosed indicates the position has been fully closed.
	// This is a terminal state: no further transitions occur.
	PositionStatusClosed
)

// Position represents an active trading position in a single instrument.
type Position struct {
	// Globally unique identifier for this position
	Id uuid.UUID `json:"id" validate:"required"`

	// Whether this is a long or short position
	Side PositionSide `json:"side" validate:"required"`

	// Net number of units held (positive for long, positive for short)
	Quantity decimal.Decimal `json:"quantity" validate:"required"`

	// Weighted average price of all opening trades
	EntryPrice decimal.Decimal `json:"entry_price" validate:"gte=0"`

	// Current lifecycle stage (Open, Closed)
	Status PositionStatus `json:"status" validate:"required"`

	// When the position was opened (UTC)
	CreatedAt time.Time `json:"created_at"`

	// When the position was closed (UTC)
	ClosedAt *time.Time `json:"closed_at,omitempty"`

	// Optional exit price
	ExitPrice *decimal.Decimal `json:"exit_price,omitempty" validate:"omitempty,gte=0"`
}

// NewPosition constructs a fresh Position.
func NewPosition(
	side PositionSide,
	quantity decimal.Decimal,
	price decimal.Decimal,
	createdAt time.Time,
) (*Position, error) {

	if quantity.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}
	if price.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidPrice, price)
	}

	position := &Position{
		Id:         uuid.New(),
		Side:       side,
		Quantity:   quantity,
		EntryPrice: price,
		Status:     PositionStatusOpen,
		CreatedAt:  createdAt,
	}
	logrus.Debugf("Position created: %v", position.String())

	return position, nil
}

// GetTotalValue returns Quantity * EntryPrice (thread-safe).
func (p *Position) GetTotalValue() decimal.Decimal {
	return p.Quantity.Mul(p.EntryPrice)
}

// GetUnrealizedPnL returns the unrealized profit/loss (thread-safe).
// For long positions: (price - EntryPrice) * Quantity
// For short positions: (EntryPrice - price) * Quantity
func (p *Position) GetUnrealizedPnL(price decimal.Decimal) decimal.Decimal {
	if p.Side == PositionSideLong {
		return price.Sub(p.EntryPrice).Mul(p.Quantity)
	}
	return p.EntryPrice.Sub(price).Mul(p.Quantity)
}

// GetRealizedPnL returns the realized profit/loss (thread-safe).
// For long positions: (ExitPrice - EntryPrice) * Quantity
// For short positions: (EntryPrice - ExitPrice) * Quantity
func (p *Position) GetRealizedPnL() decimal.Decimal {
	if p.ExitPrice == nil || p.ClosedAt == nil {
		return decimal.Zero
	}

	if p.Side == PositionSideLong {
		return p.ExitPrice.Sub(p.EntryPrice).Mul(p.Quantity)
	}
	return p.EntryPrice.Sub(*p.ExitPrice).Mul(p.Quantity)
}

// Close sets the position quantity to zero and status to closed.
func (p *Position) Close(price decimal.Decimal, closedAt time.Time) error {
    p.Status = PositionStatusClosed
    p.ExitPrice = &price
    p.ClosedAt = &closedAt
    // Set quantity to zero to reflect closed position
    p.Quantity = decimal.Zero
    return nil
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

// IsLong returns true if the position is a long position
func (p *Position) IsLong() bool {
	return p.Side == PositionSideLong
}

// IsShort returns true if the position is a short position
func (p *Position) IsShort() bool {
	return p.Side == PositionSideShort
}

// IsOpen returns true if the position is open (has quantity > 0).
func (p *Position) IsOpen() bool {
	return p.Status == PositionStatusOpen
}

// IsClosed returns true if the position is closed (quantity = 0).
func (p *Position) IsClosed() bool {
	return p.Status == PositionStatusClosed
}

// String returns a string representation of the position.
func (p *Position) String() string {
	return fmt.Sprintf(
		"Position{Id: %s, Side: %v, Quantity: %s, EntryPrice: %s, Status: %v}",
		p.Id, p.Side, p.Quantity.String(), p.EntryPrice.String(), p.Status,
	)
}
