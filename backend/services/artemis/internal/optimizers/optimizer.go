package optimizers

import (
	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type OptimizerImpl struct {
	BacktestParmaters models.BacktestParameters
}

type Optimizer interface {
	Run(strategy models.Strategy, runner strategies.Runner, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error)
}
