package models

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

// PositionStatus represents the current lifecycle stage of a trading position.
//
// Position Lifecycle:
// 1. Open: Initial state when position is established
// 2. Transitions:
//    - Direct close: Open -> Closed
//    - Partial close: Open -> PartiallyClosed -> Closed
//
// Common scenarios:
// - Full entry/exit: Open -> Closed
// - Scaling out: Open -> PartiallyClosed -> Closed
// - Position building: Open -> PartiallyClosed (adding) -> Open
type PositionStatus int

// Supported PositionStatus values.
const (
	// PositionStatusOpen indicates the position is fully open and active.
	// An open position may be closed or partially closed later.
	PositionStatusOpen PositionStatus = iota

	// PositionStatusClosed indicates the position has been fully closed.
	// This is a terminal state: no further transitions occur.
	PositionStatusClosed

	// PositionStatusPartiallyClosed indicates that some, but not all,
	// of the position's quantity has been closed.
	// A partially closed position remains active until fully closed.
	PositionStatusPartiallyClosed
)

// IsOpen reports whether ps is PositionStatusOpen.
func (ps PositionStatus) IsOpen() bool {
	return ps == PositionStatusOpen
}

// IsClosed reports whether ps is PositionStatusClosed.
func (ps PositionStatus) IsClosed() bool {
	return ps == PositionStatusClosed
}

// IsPartiallyClosed reports whether ps is PositionStatusPartiallyClosed.
func (ps PositionStatus) IsPartiallyClosed() bool {
	return ps == PositionStatusPartiallyClosed
}

// IsActive reports whether the position is still active.
// Active statuses are Open or PartiallyClosed.
func (ps PositionStatus) IsActive() bool {
	return ps.IsOpen() || ps.IsPartiallyClosed()
}

// IsFinal reports whether the position is in a terminal state.
// Final status is Closed.
func (ps PositionStatus) IsFinal() bool {
	return ps.IsClosed()
}

// String returns the human-readable name of the PositionStatus.
// It panics if ps is not one of the defined constants.
func (ps PositionStatus) String() string {
	switch ps {
	case PositionStatusOpen:
		return "Open"
	case PositionStatusClosed:
		return "Closed"
	case PositionStatusPartiallyClosed:
		return "PartiallyClosed"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrInvalidPositionStatus, int(ps)))
	}
}
