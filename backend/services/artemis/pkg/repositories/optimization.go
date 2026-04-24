package repositories

//go:generate mockgen -source=optimization.go -destination=optimization_mock.go -package=repositories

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

type OptimizationRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Optimization]
	logger *logrus.Entry
}

type OptimizationRepository interface {
	Create(ctx context.Context, optimization models.Optimization) error
	List(ctx context.Context) ([]models.Optimization, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Optimization, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

var (
	optimizationColumns = []string{
		"id",
		"strategy",
		"backtests",
		"created_at",
	}
	optimizationPrimaryKeys = []string{"id"}
	optimizationTableName   = "optimizations"
	optimizationTableSchema = `
		CREATE TABLE IF NOT EXISTS optimizations (
			id         UUID      PRIMARY KEY,
			strategy   JSONB,
			backtests  JSONB,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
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

func (r *OptimizationRepositoryImpl) List(ctx context.Context) ([]models.Optimization, error) {
	var optimizations []models.Optimization
	if err := r.repo.List(ctx, postgres.Fields{}, &optimizations); err != nil {
		return nil, err
	}
	return optimizations, nil
}

func (r *OptimizationRepositoryImpl) Get(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	var optimization models.Optimization
	if err := r.repo.Get(ctx, postgres.Fields{
		"id": id,
	}, &optimization); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrOptimizationNotFound
		}
		return nil, err
	}
	return &optimization, nil
}

func (r *OptimizationRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id})
}
