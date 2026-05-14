package repositories

//go:generate mockgen -source=optimization.go -destination=optimization_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type OptimizationRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Optimization]
	logger *logrus.Entry
}

// OptimizationRepository scopes every read/write to a user_id. Same
// rationale as BacktestRepository.
type OptimizationRepository interface {
	Create(ctx context.Context, optimization models.Optimization) error
	List(ctx context.Context, userId int32) ([]models.Optimization, error)
	Get(ctx context.Context, id int32, userId int32) (*models.Optimization, error)
	Delete(ctx context.Context, id int32, userId int32) error
}

var (
	optimizationColumns = []string{
		"id",
		"user_id",
		"strategy",
		"backtests",
		"candlestick_selector",
		"sample_rate",
		"created_at",
	}
	optimizationPrimaryKeys = []string{"id"}
	optimizationTableName   = "optimizations"
	optimizationTableSchema = `
		CREATE TABLE IF NOT EXISTS optimizations (
			id                   INTEGER          PRIMARY KEY,
			user_id              INTEGER          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			strategy             JSONB,
			backtests            JSONB,
			candlestick_selector JSONB            NOT NULL DEFAULT '{}',
			sample_rate          DOUBLE PRECISION NOT NULL DEFAULT 1.0,
			created_at           TIMESTAMP        NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS optimizations_user_id_idx ON optimizations(user_id);
		ALTER TABLE optimizations ADD COLUMN IF NOT EXISTS candlestick_selector JSONB NOT NULL DEFAULT '{}';
		ALTER TABLE optimizations ADD COLUMN IF NOT EXISTS sample_rate DOUBLE PRECISION NOT NULL DEFAULT 1.0;
	`
)

func NewOptimizationRepository(serviceName string, client *postgres.PostgresClient) OptimizationRepository {
	repo := OptimizationRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Optimization]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   optimizationTableName,
			Columns:     optimizationColumns,
			PrimaryKeys: optimizationPrimaryKeys,
			TableSchema: optimizationTableSchema,
		},
		logger: logrus.WithField("repository", optimizationTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *OptimizationRepositoryImpl) Create(ctx context.Context, optimization models.Optimization) error {
	return r.repo.Create(ctx, optimization)
}

// optimizationListPageSize caps a single ListOptimizations response.
// Each row carries an embedded backtests array; same OOM concern as
// backtests.
const optimizationListPageSize = 100

func (r *OptimizationRepositoryImpl) List(ctx context.Context, userId int32) ([]models.Optimization, error) {
	var optimizations []models.Optimization
	if err := r.repo.ListPaged(ctx, postgres.Fields{"user_id": userId}, "created_at", true, optimizationListPageSize, 0, &optimizations); err != nil {
		return nil, err
	}
	return optimizations, nil
}

func (r *OptimizationRepositoryImpl) Get(ctx context.Context, id int32, userId int32) (*models.Optimization, error) {
	var optimization models.Optimization
	if err := r.repo.Get(ctx, postgres.Fields{
		"id":      id,
		"user_id": userId,
	}, &optimization); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrOptimizationNotFound
		}
		return nil, err
	}
	return &optimization, nil
}

func (r *OptimizationRepositoryImpl) Delete(ctx context.Context, id int32, userId int32) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id, "user_id": userId})
}
