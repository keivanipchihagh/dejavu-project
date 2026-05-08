package models

import (
	"fmt"
	"time"
)

// Position represents the full lifecycle of a single trading position from
// entry to exit. The Side field distinguishes long (entry=BUY, exit=SELL)
// from short (entry=SELL, exit=BUY) positions; PnL accounting differs
// between the two and consumers should branch on Side rather than re-deriving
// it from EntryOrder.Side.
type Position struct {
	// Id is a per-backtest sequential int32 (1, 2, 3, ...). Stamped by the
	// engine; unique within a backtest, not globally.
	Id int32 `json:"id"`

	// Side is the directional bias of the position: BUY = long, SELL = short.
	Side OrderSide `json:"side"`

	// EntryOrder is the market order that opened this position. For longs
	// this is a BUY; for shorts it is a SELL.
	EntryOrder Order `json:"entry_order"`

	// ExitOrder is the market order that closed this position. For longs it
	// is a SELL; for shorts it is a BUY. Nil while the position is open.
	ExitOrder *Order `json:"exit_order,omitempty"`

	// PnL is the realized net profit or loss in quote currency, accounting
	// for commissions on both legs. Zero for open positions.
	PnL float64 `json:"pnl"`

	// PnLPct is PnL expressed as a percentage of the absolute entry notional
	// (qty × entryPrice). Zero for open positions.
	PnLPct float64 `json:"pnl_pct"`

	// OpenedAt is the timestamp of the entry signal.
	OpenedAt time.Time `json:"opened_at"`

	// ClosedAt is the timestamp of the exit signal. Nil while open.
	ClosedAt *time.Time `json:"closed_at,omitempty"`
}

// NewPosition opens a new position with the given id, side, and entry
// order. Returns an open position (ExitOrder=nil, ClosedAt=nil) — close it
// via direct field assignment from the engine when the exit signal fires.
func NewPosition(id int32, side OrderSide, entryOrder Order, openedAt time.Time) *Position {
	return &Position{
		Id:         id,
		Side:       side,
		EntryOrder: entryOrder,
		OpenedAt:   openedAt,
	}
}

// IsOpen returns true if the position has not been closed yet.
func (p *Position) IsOpen() bool { return p.ClosedAt == nil }

// IsClosed returns true if the position has been fully closed.
func (p *Position) IsClosed() bool { return p.ClosedAt != nil }

// IsLong returns true if the position is a long (entry = BUY).
func (p *Position) IsLong() bool { return p.Side.IsBuy() }

// IsShort returns true if the position is a short (entry = SELL).
func (p *Position) IsShort() bool { return p.Side.IsSell() }

// IsWinner returns true if this closed position was profitable (PnL > 0).
func (p *Position) IsWinner() bool { return p.IsClosed() && p.PnL > 0 }

// IsLoser returns true if this closed position broke even or lost (PnL <= 0).
func (p *Position) IsLoser() bool { return p.IsClosed() && p.PnL <= 0 }

func (p *Position) String() string {
	if p.IsOpen() {
		return fmt.Sprintf(
			"Position{Id: %d, Side: %s, EntryPrice: %g, Qty: %g, Status: open}",
			p.Id, p.Side, p.EntryOrder.Price, p.EntryOrder.Quantity,
		)
	}
	return fmt.Sprintf(
		"Position{Id: %d, Side: %s, EntryPrice: %g, ExitPrice: %g, Qty: %g, PnL: %g (%.2f%%), Status: closed}",
		p.Id, p.Side, p.EntryOrder.Price, p.ExitOrder.Price, p.EntryOrder.Quantity, p.PnL, p.PnLPct,
	)
}
