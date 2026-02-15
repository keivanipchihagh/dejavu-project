package strategies

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

// Runner runs a strategy with protobuf parameters and candlesticks.
type Runner func(parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error)

var Registry = make(map[string]Runner)

// RegisterStrategy registers a strategy that uses typed parameters P.
// Adding a new strategy only requires calling this from init() with the strategy's Run method.
func RegisterStrategy[P any](name string, run func(P, []models.CandleStick) ([]models.Signal, error)) {
	Registry[name] = func(parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
		parsed, err := utils.ParseParameters[P](parameters)
		if err != nil {
			return nil, err
		}
		return run(parsed, candlesticks)
	}
}

func init() {
	RegisterStrategy("rsi", NewRsi().Run)
}

func Run(name string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	runner, ok := Registry[name]
	if !ok {
		return nil, pkg.ErrNotFound
	}
	return runner(parameters, candlesticks)
}
