package optimizaers

import (
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type OptimizerImpl struct {
	BacktestConfigs *models.BacktestConfigs
}

type Optimizer interface {
	Run(strategy strategies.LegacyStrategy, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error)
}
