package position

import (
	"fmt"

	"github.com/dejavu-project/services/artemis/pkg"
)

type PositionStatus int

const (
	// PositionStatusOpen indicates the position is fully open and active.
	// An open position may be closed or partially closed later.
	PositionStatusOpen PositionStatus = iota

	// PositionStatusClosed indicates the position has been fully closed.
	// This is a terminal state: no further transitions occur.
	PositionStatusClosed
)

// IsOpen returns true if the position is open (has quantity > 0).
func (p PositionStatus) IsOpen() bool {
	return p == PositionStatusOpen
}

// IsClosed returns true if the position is closed (quantity = 0).
func (p PositionStatus) IsClosed() bool {
	return p == PositionStatusClosed
}

func (p PositionStatus) String() string {
	switch p {
	case PositionStatusOpen:
		return "open"
	case PositionStatusClosed:
		return "closed"
	default:
		panic(fmt.Errorf("%w: %d", pkg.ErrUnknownPositionStatus, p))
	}
}
