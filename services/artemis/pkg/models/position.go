package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Position represents the full lifecycle of a single trading position from entry (buy)
// to exit (sell). In the backtest engine each closed Position corresponds to one
// round-trip buy-sell pair; an open Position has a nil ExitOrder and ClosedAt.
type Position struct {
	// Id is the unique identifier for this position.
	Id uuid.UUID `json:"id"`

	// EntryOrder is the market buy order that opened this position.
	EntryOrder Order `json:"entry_order"`

	// ExitOrder is the market sell order that closed this position.
	// It is nil when the position is still open at the end of the simulation.
	ExitOrder *Order `json:"exit_order,omitempty"`

	// PnL is the net profit or loss in quote currency for this position,
	// accounting for commissions on both the entry and exit sides.
	// It is 0 for open (unrealized) positions.
	PnL float64 `json:"pnl"`

	// PnLPct is the profit or loss expressed as a percentage of the total
	// entry cost (quantity × entryPrice × (1 + commissionPtc)).
	// It is 0 for open positions.
	PnLPct float64 `json:"pnl_pct"`

	// OpenedAt is the timestamp of the entry signal that opened this position.
	OpenedAt time.Time `json:"opened_at"`

	// ClosedAt is the timestamp of the exit signal that closed this position.
	// It is nil for positions still open at the end of the backtest.
	ClosedAt *time.Time `json:"closed_at,omitempty"`
}

// IsOpen returns true if the position has not been closed yet.
func (p *Position) IsOpen() bool {
	return p.ClosedAt == nil
}

// IsClosed returns true if the position has been fully closed.
func (p *Position) IsClosed() bool {
	return p.ClosedAt != nil
}

// IsWinner returns true if this closed position was profitable (PnL > 0).
func (p *Position) IsWinner() bool {
	return p.IsClosed() && p.PnL > 0
}

// IsLoser returns true if this closed position was at a loss or broke even (PnL <= 0).
func (p *Position) IsLoser() bool {
	return p.IsClosed() && p.PnL <= 0
}

func (p *Position) String() string {
	if p.IsOpen() {
		return fmt.Sprintf(
			"Position{Id: %s, EntryPrice: %g, Qty: %g, Status: open}",
			p.Id, p.EntryOrder.Price, p.EntryOrder.Quantity,
		)
	}
	return fmt.Sprintf(
		"Position{Id: %s, EntryPrice: %g, ExitPrice: %g, Qty: %g, PnL: %g (%.2f%%), Status: closed}",
		p.Id, p.EntryOrder.Price, p.ExitOrder.Price, p.EntryOrder.Quantity, p.PnL, p.PnLPct,
	)
}
