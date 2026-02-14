package strategies

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyStrategy{
	"rsi": &LegacyAdapter[RsiParameters]{strategy: NewRsi()},
}

// Generic strategy interface that allows specific output types
type Strategy[T any] interface {
	ParseParameters(*structpb.Struct) (any, error)
	Run(parameters any, candlesticks []models.CandleStick) ([]models.Signal, error)
}

// Legacy interface for backward compatibility
type LegacyStrategy interface {
	ParseParameters(*structpb.Struct) (any, error)
	Run(parameters any, candlesticks []models.CandleStick) ([]models.Signal, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	strategy Strategy[T]
}

func (a *LegacyAdapter[T]) ParseParameters(s *structpb.Struct) (any, error) {
	return a.strategy.ParseParameters(s)
}

func (a *LegacyAdapter[T]) Run(parameters any, candlesticks []models.CandleStick) ([]models.Signal, error) {
	return a.strategy.Run(parameters, candlesticks)
}
