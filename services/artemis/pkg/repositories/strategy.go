package repositories

//go:generate mockgen -source=strategy.go -destination=strategy_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v4"
	"github.com/sirupsen/logrus"
)

type StrategyRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Strategy]
	logger *logrus.Entry
}

type StrategyRepository interface {
	Create(ctx context.Context, strategy models.Strategy) error
	List(ctx context.Context) ([]models.Strategy, error)
	Get(ctx context.Context, id string) (*models.Strategy, error)
}

var (
	strategyColumns = []string{
		"id",
		"name",
		"acronym",
		"description",
		"category",
		"tags",
		"parameters",
	}
	strategyPrimaryKeys = []string{"id"}
	strategyTableName   = "strategies"
	strategyTableSchema = `
		CREATE TABLE IF NOT EXISTS strategies (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			acronym VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			category VARCHAR(255) NOT NULL,
			tags JSONB NOT NULL,
			parameters JSONB NOT NULL,
		);
	`
)

func NewStrategyRepository(serviceName string, client *postgres.PostgresClient) StrategyRepository {
	repo := StrategyRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Strategy]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   strategyTableName,
			Columns:     strategyColumns,
			PrimaryKeys: strategyPrimaryKeys,
			TableSchema: strategyTableSchema,
		},
		logger: logrus.WithField("repository", strategyTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *StrategyRepositoryImpl) Create(ctx context.Context, strategy models.Strategy) error {
	return r.repo.Create(ctx, strategy)
}

func (r *StrategyRepositoryImpl) List(ctx context.Context) ([]models.Strategy, error) {
	var strategies []models.Strategy
	if err := r.repo.List(ctx, postgres.Fields{}, &strategies); err != nil {
		return nil, err
	}
	return strategies, nil
}

func (r *StrategyRepositoryImpl) Get(ctx context.Context, id string) (*models.Strategy, error) {
	var strategy models.Strategy
	if err := r.repo.Get(ctx, postgres.Fields{
		"id": id,
	}, &strategy); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrNotFound
		}
		return nil, err
	}
	return &strategy, nil
}
