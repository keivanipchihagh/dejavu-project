package optimizers

import (
	"context"

	"github.com/dejavu-project/services/artemis/internal/strategies"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"google.golang.org/protobuf/types/known/structpb"
)

type OptimizerImpl struct {
	BacktestParmaters models.BacktestParameters
}

// Optimizer runs a parameter grid against a strategy. Run honors ctx
// cancellation between combinations so a client disconnect doesn't
// leave a runaway grid burning CPU and writing orphaned results.
type Optimizer interface {
	Run(ctx context.Context, strategy models.Strategy, runner strategies.Runner, parametersGrid []*structpb.Struct, candlesticks []models.CandleStick) (*models.Optimization, error)
}
