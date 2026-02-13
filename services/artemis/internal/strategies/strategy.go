package strategies

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

var Registry = map[string]LegacyStrategy{
	"rsi": &LegacyAdapter[RsiArguments]{strategy: NewRsi()},
}

// Generic strategy interface that allows specific output types
type Strategy[T any] interface {
	ParseArguments(*structpb.Struct) (any, error)
	Run(arguments any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error)
}

// Legacy interface for backward compatibility
type LegacyStrategy interface {
	ParseArguments(*structpb.Struct) (any, error)
	Run(arguments any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error)
}

// Adapter to convert generic strategies to legacy interface
type LegacyAdapter[T any] struct {
	strategy Strategy[T]
}

func (a *LegacyAdapter[T]) ParseArguments(s *structpb.Struct) (any, error) {
	return a.strategy.ParseArguments(s)
}

func (a *LegacyAdapter[T]) Run(arguments any, candlesticks []hermesModels.CandleStick) ([]models.Signal, error) {
	return a.strategy.Run(arguments, candlesticks)
}
