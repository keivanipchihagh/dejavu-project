package strategies

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

// Runner runs a strategy with protobuf parameters and candlesticks.
type Runner func(parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error)

type Strategy struct {
	BaseStrategy models.Strategy
	Runner       Runner
}

var Registry = make(map[string]Strategy)

// RegisterStrategy registers a strategy that uses typed parameters P.
func RegisterStrategy[P any](strategy models.Strategy, run func(P, []models.CandleStick) ([]models.Signal, error)) {
	Registry[strategy.Id] = Strategy{
		BaseStrategy: strategy,
		Runner: func(parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
			parsed, err := utils.ParseParameters[P](parameters)
			if err != nil {
				return nil, err
			}
			return run(parsed, candlesticks)
		},
	}
}

func InitRegistry() {
	rsi := NewRsi()
	RegisterStrategy(rsi.Strategy, rsi.Run)
	macdCrossover := NewMacdCrossover()
	RegisterStrategy(macdCrossover.Strategy, macdCrossover.Run)
	bbandsBreakout := NewBbandsBreakout()
	RegisterStrategy(bbandsBreakout.Strategy, bbandsBreakout.Run)
	maCrossover := NewMaCrossover()
	RegisterStrategy(maCrossover.Strategy, maCrossover.Run)
}

func Run(id string, parameters *structpb.Struct, candlesticks []models.CandleStick) ([]models.Signal, error) {
	strategy, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	return strategy.Runner(parameters, candlesticks)
}

func GetStrategy(id string) (*models.Strategy, error) {
	strategy, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrStrategyNotFound
	}
	s := strategy.BaseStrategy
	return &s, nil
}

func ListStrategies() []models.Strategy {
	strategies := make([]models.Strategy, 0, len(Registry))
	for _, s := range Registry {
		strategies = append(strategies, s.BaseStrategy)
	}
	return strategies
}
