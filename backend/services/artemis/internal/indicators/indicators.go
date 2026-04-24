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
	models.Indicator
	Runner Runner
}

var Registry = make(map[string]Indicator)

// RegisterIndicator registers an indicator that uses typed parameters P and output O.
func RegisterIndicator[P any, O any](base models.Indicator, run func(P, []models.CandleStick) (*O, error)) {
	Registry[base.Id] = Indicator{
		Indicator: base,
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
	RegisterIndicator(rsi.Base, rsi.Run)
	sma := NewSma()
	RegisterIndicator(sma.Base, sma.Run)
	ema := NewEma()
	RegisterIndicator(ema.Base, ema.Run)
	smma := NewSmma()
	RegisterIndicator(smma.Base, smma.Run)
	wma := NewWma()
	RegisterIndicator(wma.Base, wma.Run)
	macd := NewMacd()
	RegisterIndicator(macd.Base, macd.Run)
	ichimoku := NewIchimoku()
	RegisterIndicator(ichimoku.Base, ichimoku.Run)
	bBands := NewBbands()
	RegisterIndicator(bBands.Base, bBands.Run)
	stochastic := NewStochastic()
	RegisterIndicator(stochastic.Base, stochastic.Run)
	cci := NewCci()
	RegisterIndicator(cci.Base, cci.Run)
	atr := NewAtr()
	RegisterIndicator(atr.Base, atr.Run)
	adx := NewAdx()
	RegisterIndicator(adx.Base, adx.Run)
	psar := NewPsar()
	RegisterIndicator(psar.Base, psar.Run)
	obv := NewObv()
	RegisterIndicator(obv.Base, obv.Run)
}

func Run(id string, parameters *structpb.Struct, candlesticks []models.CandleStick) (map[string][]float64, error) {
	indicator, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrIndicatorNotFound
	}
	return indicator.Runner(parameters, candlesticks)
}

func GetIndicator(id string) (*models.Indicator, error) {
	indicator, ok := Registry[id]
	if !ok {
		return nil, pkg.ErrIndicatorNotFound
	}
	ind := indicator.Indicator
	return &ind, nil
}

func ListIndicators() []models.Indicator {
	indicators := make([]models.Indicator, 0, len(Registry))
	for _, ind := range Registry {
		indicators = append(indicators, ind.Indicator)
	}
	return indicators
}
