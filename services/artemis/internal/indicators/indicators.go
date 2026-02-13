package indicators

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyIndicator{
	"rsi":      &LegacyAdapter[RsiArguments]{indicator: NewRsi()},
	"ichimoku": &LegacyAdapter[IchimokuArguments]{indicator: NewIchimoku()},
}

// Generic strategy interface that allows specific output types
type Indicator[T any] interface {
	ParseArguments(*structpb.Struct) (any, error)
	Run(arguments any, candlesticks []models.CandleStick) (map[string][]float64, error)
}

// Generic strategy interface that allows specific output types
type LegacyIndicator interface {
	ParseArguments(*structpb.Struct) (any, error)
	Run(arguments any, candlesticks []models.CandleStick) (map[string][]float64, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	indicator Indicator[T]
}

func (a *LegacyAdapter[T]) ParseArguments(s *structpb.Struct) (any, error) {
	return a.indicator.ParseArguments(s)
}

func (a *LegacyAdapter[T]) Run(arguments any, candlesticks []models.CandleStick) (map[string][]float64, error) {
	return a.indicator.Run(arguments, candlesticks)
}
