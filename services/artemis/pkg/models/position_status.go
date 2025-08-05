package models

// PositionStatus represents the current status of a position
type PositionStatus int

const (
	// PositionStatusOpen represents an open position
	PositionStatusOpen PositionStatus = iota
	// PositionStatusClosed represents a closed position
	PositionStatusClosed
	// PositionStatusPartiallyClosed represents a position that has been partially closed
	PositionStatusPartiallyClosed
)
