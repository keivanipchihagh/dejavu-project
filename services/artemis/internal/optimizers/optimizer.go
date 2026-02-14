package optimizers

import (
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type OptimizerImpl struct {
	Capital       float64
	CommissionPtc float64
}

type Optimizer interface {
	Run(strategy strategies.LegacyStrategy, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error)
}
