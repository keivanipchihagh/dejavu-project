package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
)

type BacktestRepositoryImpl struct {
	repo   *postgres.RepoImpl[models.Backtest]
	logger *logrus.Entry
}

type BacktestRepository interface {
	Create(ctx context.Context, backtest models.Backtest) error
	List(ctx context.Context, conditions postgres.Fields) ([]models.Backtest, error)
	GetByID(ctx context.Context, id int64) (*models.Backtest, error)
}

var (
	backtestColumns = []string{
		"config",
		"portfolio",
		"position",
		"trades",
		"orders",
		"current_price",
	}
	backtestPrimaryKeys = []string{}
	backtestTableName   = "backtests"
	backtestTableSchema = `
		CREATE TABLE IF NOT EXISTS backtests (
			config JSONB NOT NULL,
			portfolio JSONB NOT NULL,
			position JSONB NOT NULL,
			trades JSONB NOT NULL,
			orders JSONB NOT NULL,
			current_price DECIMAL(20,8) NOT NULL
		);
	`
)

func NewBacktestRepository(serviceName string, client *postgres.PostgresClient) BacktestRepository {
	repo := BacktestRepositoryImpl{
		repo: &postgres.RepoImpl[models.Backtest]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   backtestTableName,
			Columns:     backtestColumns,
			PrimaryKeys: backtestPrimaryKeys,
			TableSchema: backtestTableSchema,
		},
		logger: logrus.WithField("repository", backtestTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *BacktestRepositoryImpl) Create(ctx context.Context, backtest models.Backtest) error {
	return r.repo.Create(ctx, backtest)
}

func (r *BacktestRepositoryImpl) List(ctx context.Context, conditions postgres.Fields) ([]models.Backtest, error) {
	var backtests []models.Backtest
	err := r.repo.List(ctx, conditions, &backtests)
	if err != nil {
		return nil, err
	}
	return backtests, nil
}

func (r *BacktestRepositoryImpl) GetByID(ctx context.Context, id int64) (*models.Backtest, error) {
	var backtest models.Backtest
	err := r.repo.Get(ctx, postgres.Fields{"id": id}, &backtest)
	if err != nil {
		return nil, err
	}
	return &backtest, nil
}
