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
	Price     float64   `json:"price" validate:"required"`
	Timestamp time.Time `json:"timestamp" validate:"required"`
}

// NewSignal creates a new Signal instance.
func NewSignal(Price float64, side OrderSide, timestamp time.Time) (*Signal, error) {
	signal := &Signal{
		Id:        uuid.New(),
		Price:     Price,
		Side:      side,
		Timestamp: timestamp,
	}
	logrus.Debugf("Signal created: %v", signal.String())
	return signal, nil
}

func (s *Signal) String() string {
	return fmt.Sprintf("Signal{Id: %s, Price: %v, Side: %s, Timestamp: %v}", s.Id, s.Price, s.Side, s.Timestamp)
}
