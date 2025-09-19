package strategies

import (
	"errors"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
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

// Parse takes a strategy name and a map of parameters and returns a Strategy
func Parse(name string, params map[string]any) (Strategy, error) {
	switch name {
	case "rsi":
		var obj RsiParams
		utils.ParseToStruct(params, &obj)
		return NewRsi(obj)
	default:
		return nil, errors.New("unknown strategy")
	}
}
