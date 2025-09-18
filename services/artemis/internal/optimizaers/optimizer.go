package optimizaers

import "github.com/dejavu-project/services/artemis/pkg/models"

type Optimizer interface {
}

type OptimizerImpl struct {
	signals []*models.Signal
}

func (o *OptimizerImpl) NewOptimizer(signals []*models.Signal) Optimizer {
	return OptimizerImpl{
		signals: signals,
	}
}

func (o *OptimizerImpl) GetAllCombinations() {
}

func (o *OptimizerImpl) Optimize(signals []*models.Signal) ([]*models.Signal, error) {
	return nil, nil
}
