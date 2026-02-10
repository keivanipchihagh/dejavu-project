package indicators

import (
	"github.com/dejavu-project/services/artemis/internal/indicators/ichimoku"
	"github.com/dejavu-project/services/artemis/internal/indicators/rsi"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

// Registry maps indicator id to implementation.
var Registry = map[string]Indicator{
	"rsi":      rsi.NewRsi(),
	"ichimoku": ichimoku.NewIchimoku(),
}

// Indicator is the single interface for all indicators.
type Indicator interface {
	ParseConfig(*structpb.Struct) (any, error)
	Run(params any, candlesticks []hermesModels.CandleStick) (map[string][]float64, error)
}
