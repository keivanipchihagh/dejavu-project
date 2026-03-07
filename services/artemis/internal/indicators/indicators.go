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
	Runner Runner
}

var Registry = make(map[string]Indicator)

// RegisterIndicator registers an indicator thatmak uses typed parameters P and output O.
// Adding a new indicator only requires calling this from init() with the indicator's Run method.
func RegisterIndicator[P any, O any](id string, run func(P, []models.CandleStick) (*O, error)) {
	Registry[id] = Indicator{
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
	RegisterIndicator(rsi.Id, rsi.Run)
	sma := NewSma()
	RegisterIndicator(sma.Id, sma.Run)
	ema := NewEma()
	RegisterIndicator(ema.Id, ema.Run)
	smma := NewSmma()
	RegisterIndicator(smma.Id, smma.Run)
	wma := NewWma()
	RegisterIndicator(wma.Id, wma.Run)
	macd := NewMacd()
	RegisterIndicator(macd.Id, macd.Run)
	ichimoku := NewIchimoku()
	RegisterIndicator(ichimoku.Id, ichimoku.Run)
	bBands := NewBbands()
	RegisterIndicator(bBands.Id, bBands.Run)
	stochastic := NewStochastic()
	RegisterIndicator(stochastic.Id, stochastic.Run)
	cci := NewCci()
	RegisterIndicator(cci.Id, cci.Run)
	atr := NewAtr()
	RegisterIndicator(atr.Id, atr.Run)
}

func Run(id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	indicator, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrIndicatorNotFound
	}
	return indicator.Runner(parameters, candlesticks)
}
