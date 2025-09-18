package strategies

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermes "github.com/dejavu-project/services/hermes/pkg/models"
)

type strategyImpl struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Acronym     string   `json:"acronym,omitempty"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags,omitempty"`
}

type Strategy interface {
	Calculate(candlesticks []*hermes.CandleStick) (signals []*models.Signal, err error)
}
