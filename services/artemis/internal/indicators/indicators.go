package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyIndicator{
	"rsi":      &LegacyAdapter[RsiParameters]{indicator: NewRsi()},
	"ichimoku": &LegacyAdapter[IchimokuParameters]{indicator: NewIchimoku()},
}

// Generic strategy interface that allows specific output types
type Indicator[T any] interface {
	ParseParameters(*structpb.Struct) (any, error)
	Run(parameters any, candlesticks []models.CandleStick) (map[string][]float64, error)
}

// Generic strategy interface that allows specific output types
type LegacyIndicator interface {
	ParseParameters(*structpb.Struct) (any, error)
	Run(parameters any, candlesticks []models.CandleStick) (map[string][]float64, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	indicator Indicator[T]
}

func (a *LegacyAdapter[T]) ParseParameters(s *structpb.Struct) (any, error) {
	return a.indicator.ParseParameters(s)
}

func (a *LegacyAdapter[T]) Run(parameters any, candlesticks []models.CandleStick) (map[string][]float64, error) {
	return a.indicator.Run(parameters, candlesticks)
}
