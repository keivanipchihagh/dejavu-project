package repositories

//go:generate mockgen -source=indicator.go -destination=indicator_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v4"
	"github.com/sirupsen/logrus"
)

type IndicatorRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Indicator]
	logger *logrus.Entry
}

type IndicatorRepository interface {
	CreateOrUpdate(ctx context.Context, indicator models.Indicator) error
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
			id          VARCHAR(32) PRIMARY KEY,
			name        VARCHAR(32) UNIQUE NOT NULL,
			acronym     VARCHAR(8)  UNIQUE NOT NULL,
			description TEXT        NOT NULL,
			category    VARCHAR(32) NOT NULL,
			tags        JSONB       NOT NULL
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
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *IndicatorRepositoryImpl) CreateOrUpdate(ctx context.Context, indicator models.Indicator) error {
	return r.repo.CreateOrUpdate(ctx, indicator)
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
	if err := r.repo.Get(ctx, postgres.Fields{"id": id}, &indicator); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &indicator, nil
}
