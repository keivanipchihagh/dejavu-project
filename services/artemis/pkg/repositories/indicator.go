package repositories

//go:generate mockgen -source=indicator.go -destination=indicator_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v4"
	"github.com/sirupsen/logrus"
)

type IndicatorRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Indicator]
	logger *logrus.Entry
}

type IndicatorRepository interface {
	Create(ctx context.Context, indicator models.Indicator) error
	List(ctx context.Context) ([]models.Indicator, error)
	Get(ctx context.Context, id string) (*models.Indicator, error)
}

var (
	indicatorColumns = []string{
		"id",
		"name",
		"acronym",
		"description",
		"category",
		"tags",
	}
	indicatorPrimaryKeys = []string{"id"}
	indicatorTableName   = "indicators"
	indicatorTableSchema = `
		CREATE TABLE IF NOT EXISTS indicators (
			id VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			acronym VARCHAR(255) NOT NULL,
			description TEXT NOT NULL,
			category VARCHAR(255) NOT NULL,
			tags JSONB NOT NULL,
		);
	`
)

func NewIndicatorRepository(serviceName string, client *postgres.PostgresClient) IndicatorRepository {
	repo := IndicatorRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Indicator]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   indicatorTableName,
			Columns:     indicatorColumns,
			PrimaryKeys: indicatorPrimaryKeys,
			TableSchema: indicatorTableSchema,
		},
		logger: logrus.WithField("repository", indicatorTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *IndicatorRepositoryImpl) Create(ctx context.Context, indicator models.Indicator) error {
	return r.repo.Create(ctx, indicator)
}

func (r *IndicatorRepositoryImpl) List(ctx context.Context) ([]models.Indicator, error) {
	var indicators []models.Indicator
	if err := r.repo.List(ctx, postgres.Fields{}, &indicators); err != nil {
		return nil, err
	}
	return indicators, nil
}

func (r *IndicatorRepositoryImpl) Get(ctx context.Context, id string) (*models.Indicator, error) {
	var indicator models.Indicator
	if err := r.repo.Get(ctx, postgres.Fields{
		"id": id,
	}, &indicator); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrNotFound
		}
		return nil, err
	}
	return &indicator, nil
}
