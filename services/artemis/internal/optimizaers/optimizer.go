package optimizaers

import (
	"github.com/dejavu-project/services/artemis/pkg/models"
	hermesModels "github.com/dejavu-project/services/hermes/pkg/models"
)

type OptimizerImpl struct {
	BacktestConfig *models.BacktestConfig
}

type Optimizer interface {
	Optimize(strategyname string, paramGrid map[string][]any, candlesticks []*hermesModels.CandleStick) error
}
