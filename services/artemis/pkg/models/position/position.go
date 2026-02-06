package position

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Position struct {
	Id         uuid.UUID      `json:"id" validate:"required"`
	Side       PositionSide   `json:"side" validate:"required"`
	Quantity   float64        `json:"quantity" validate:"required"`
	EntryPrice float64        `json:"entry_price" validate:"gte=0"`
	Status     PositionStatus `json:"status" validate:"required"`
	CreatedAt  time.Time      `json:"created_at" validate:"required"`
	ClosedAt   *time.Time     `json:"closed_at,omitempty"`
	ExitPrice  *float64       `json:"exit_price,omitempty" validate:"omitempty,gte=0"`
}

// NewPosition creates a new position.
func NewPosition(
	side PositionSide,
	quantity float64,
	price float64,
	createdAt time.Time,
) (*Position, error) {

	if quantity <= 0 {
		return nil, fmt.Errorf("%w: %v", pkg.ErrInvalidQuantity, quantity)
	}
	if price <= 0 {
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

// GetTotalValue returns the total value of the position.
func (p *Position) GetTotalValue() float64 {
	return p.Quantity * p.EntryPrice
}

// GetUnrealizedPnL returns the unrealized profit/loss.
//   - For long positions: (price - EntryPrice) * Quantity
//   - For short positions: (EntryPrice - price) * Quantity
func (p *Position) GetUnrealizedPnL(price float64) float64 {
	if p.Side == PositionSideLong {
		return price - p.EntryPrice*p.Quantity
	}
	return p.EntryPrice - price*p.Quantity
}

// GetRealizedPnL returns the realized profit/loss.
//   - For long positions: (ExitPrice - EntryPrice) * Quantity
//   - For short positions: (EntryPrice - ExitPrice) * Quantity
func (p *Position) GetRealizedPnL() float64 {
	if p.ExitPrice == nil || p.ClosedAt == nil {
		return 0
	}

	if p.Side == PositionSideLong {
		return *p.ExitPrice - p.EntryPrice*p.Quantity
	}
	return p.EntryPrice - *p.ExitPrice*p.Quantity
}

// Close closes the position.
func (p *Position) Close(price float64, closedAt time.Time) error {
	p.Quantity = 0
	p.Status = PositionStatusClosed
	p.ExitPrice = &price
	p.ClosedAt = &closedAt
	return nil
}

func (p *Position) String() string {
	return fmt.Sprintf(
		"Position{Id: %s, Side: %v, Quantity: %f, EntryPrice: %f, Status: %v}",
		p.Id, p.Side, p.Quantity, p.EntryPrice, p.Status,
	)
}
