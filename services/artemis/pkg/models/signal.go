package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Signal struct {
	Id        uuid.UUID `json:"id" validate:"required"`
	Side      OrderSide `json:"side" validate:"required"`
	Timestamp time.Time `json:"timestamp" validate:"required"`
}

// NewSignal creates a new Signal instance.
func NewSignal(side OrderSide, timestamp time.Time) (*Signal, error) {
	signal := &Signal{
		Id:        uuid.New(),
		Side:      side,
		Timestamp: timestamp,
	}
	logrus.Debugf("Signal created: %v", signal.String())
	return signal, nil
}

func (s *Signal) String() string {
	return fmt.Sprintf("Signal{Id: %s, Side: %s, Timestamp: %v}", s.Id, s.Side, s.Timestamp)
}
