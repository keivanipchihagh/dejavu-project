package repositories

//go:generate mockgen -source=backtest.go -destination=backtest_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type BacktestRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Backtest]
	logger *logrus.Entry
}

type BacktestRepository interface {
	Create(ctx context.Context, backtest models.Backtest) error
	List(ctx context.Context) ([]models.Backtest, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Backtest, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var (
	backtestColumns = []string{
		"id",
		"parameters",
		"signals",
		"orders",
		"positions",
		"candlesticks",
		"cash",
		"created_at",
	}
	backtestPrimaryKeys = []string{"id"}
	backtestTableName   = "backtests"
	backtestTableSchema = `
		CREATE TABLE IF NOT EXISTS backtests (
			id           UUID          PRIMARY KEY,
			parameters   JSONB         NOT NULL,
			signals      JSONB         NOT NULL DEFAULT '[]',
			orders       JSONB         NOT NULL DEFAULT '[]',
			positions    JSONB         NOT NULL DEFAULT '[]',
			candlesticks JSONB         NOT NULL DEFAULT '[]',
			cash         DECIMAL(20,8) NOT NULL DEFAULT 0,
			created_at   TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
)

func NewBacktestRepository(serviceName string, client *postgres.PostgresClient) BacktestRepository {
	repo := BacktestRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Backtest]{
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

func (r *BacktestRepositoryImpl) List(ctx context.Context) ([]models.Backtest, error) {
	var backtests []models.Backtest
	if err := r.repo.List(ctx, postgres.Fields{}, &backtests); err != nil {
		return nil, err
	}
	return backtests, nil
}

func (r *BacktestRepositoryImpl) Get(ctx context.Context, id uuid.UUID) (*models.Backtest, error) {
	var backtest models.Backtest
	if err := r.repo.Get(ctx, postgres.Fields{
		"id": id,
	}, &backtest); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrBacktestNotFound
		}
		return nil, err
	}
	return &backtest, nil
}

func (r *BacktestRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id})
}
