package models

import (
	"fmt"
	"time"

	"github.com/dejavu-project/services/artemis/pkg/models/order"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type Signal struct {
	Id        uuid.UUID       `json:"id" validate:"required"`
	Side      order.OrderSide `json:"side" validate:"required"`
	CreatedAt time.Time       `json:"created_at" validate:"required"`
}

// NewSignal creates a new Signal instance.
func NewSignal(side order.OrderSide, createdAt time.Time) (*Signal, error) {
	signal := &Signal{
		Id:        uuid.New(),
		Side:      side,
		CreatedAt: createdAt,
	}
	logrus.Debugf("Signal created: %v", signal.String())
	return signal, nil
}

func (s *Signal) String() string {
	return fmt.Sprintf("Signal{Id: %s, Side: %s, CreatedAt: %v}", s.Id, s.Side, s.CreatedAt)
}
