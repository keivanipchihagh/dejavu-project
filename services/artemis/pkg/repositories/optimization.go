package repositories

//go:generate mockgen -source=optimization.go -destination=mocks/optimization_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type OptimizationRepoImpl struct {
	repo   *postgres.RepoImpl[models.Optimization]
	logger *logrus.Entry
}

type OptimizationRepo interface {
	Create(ctx context.Context, optimization models.Optimization) error
	List(ctx context.Context) ([]models.Optimization, error)
	Get(ctx context.Context, id uuid.UUID) (*models.Optimization, error)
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
			id UUID PRIMARY KEY,
			strategy JSONB,
			backtests JSONB,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
)

func NewOptimizationRepo(serviceName string, client *postgres.PostgresClient) OptimizationRepo {
	repo := OptimizationRepoImpl{
		repo: &postgres.RepoImpl[models.Optimization]{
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

func (r *OptimizationRepoImpl) Create(ctx context.Context, optimization models.Optimization) error {
	return r.repo.Create(ctx, optimization)
}

func (r *OptimizationRepoImpl) List(ctx context.Context) ([]models.Optimization, error) {
	var optimizations []models.Optimization
	if err := r.repo.List(ctx, postgres.Fields{}, &optimizations); err != nil {
		return nil, err
	}
	return optimizations, nil
}

func (r *OptimizationRepoImpl) Get(ctx context.Context, id uuid.UUID) (*models.Optimization, error) {
	var optimization models.Optimization
	if err := r.repo.Get(ctx, postgres.Fields{"id": id}, &optimization); err != nil {
		if err == postgres.ErrRecordNotFound {
			return nil, nil // Return nil for not found
		}
		return nil, err
	}
	return &optimization, nil
}
