package strategies

import (
	"errors"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	hermes "github.com/dejavu-project/services/hermes/pkg/models"
)

type Strategy interface {
	Run(candlesticks []*hermes.CandleStick) (signals []*models.Signal, err error)
}

// Parse takes a strategy name and a map of parameters and returns a Strategy
func Parse(name string, params map[string]interface{}) (Strategy, error) {
	switch name {
	case "rsi":
		var obj RsiParams
		utils.ParseToStruct(params, &obj)
		return NewRsi(obj)
	default:
		return nil, errors.New("unknown strategy")
	}
}
