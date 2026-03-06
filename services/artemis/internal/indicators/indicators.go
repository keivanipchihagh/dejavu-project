package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/dejavu-project/services/artemis/pkg/utils"
	"google.golang.org/protobuf/types/known/structpb"
)

// Runner runs an indicator with protobuf parameters and candlesticks.
type Runner func(parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error)

type Indicator struct {
	BaseIndicator models.Indicator
	Runner        Runner
}

var Registry = make(map[string]Indicator)

// RegisterIndicator registers an indicator that uses typed parameters P and output O.
// Adding a new indicator only requires calling this from init() with the indicator's Run method.
func RegisterIndicator[P any, O any](indicator models.Indicator, run func(P, []models.CandleStick) (*O, error)) {
	Registry[indicator.Id] = Indicator{
		BaseIndicator: indicator,
		Runner: func(parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
			parsed, err := utils.ParseParameters[P](parameters)
			if err != nil {
				return nil, err
			}
			out, err := run(parsed, candlesticks)
			if err != nil {
				return nil, err
			}
			return utils.StructToMapSlices(out), nil
		},
	}
}

func InitRegistry() {
	rsi := NewRsi()
	RegisterIndicator(rsi.Indicator, rsi.Run)
}

func Run(id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	indicator, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrIndicatorNotFound
	}
	return indicator.Runner(parameters, candlesticks)
}
