package indicators

import (
	"github.com/dejavu-project/services/artemis/internal/indicators/ichimoku"
	"github.com/dejavu-project/services/artemis/internal/indicators/rsi"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyIndicator{
	"rsi":      &LegacyAdapter[rsi.RsiConfig]{indicator: rsi.NewRsi()},
	"ichimoku": &LegacyAdapter[ichimoku.IchimokuConfig]{indicator: ichimoku.NewIchimoku()},
}

// Generic strategy interface that allows specific output types
type Indicator[T any] interface {
	ParseConfig(*structpb.Struct) (any, error)
	Run(config any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error)
}

// Generic strategy interface that allows specific output types
type LegacyIndicator interface {
	ParseConfig(*structpb.Struct) (any, error)
	Run(config any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	indicator Indicator[T]
}

func (a *LegacyAdapter[T]) ParseConfig(s *structpb.Struct) (any, error) {
	return a.indicator.ParseConfig(s)
}

func (a *LegacyAdapter[T]) Run(config any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error) {
	return a.indicator.Run(config, candlesticks)
}
