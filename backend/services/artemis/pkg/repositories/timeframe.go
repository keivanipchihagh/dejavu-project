package repositories

//go:generate mockgen -source=timeframe.go -destination=timeframe_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type TimeframeRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Timeframe]
	logger *logrus.Entry
}

type TimeframeRepository interface {
	CreateOrUpdate(ctx context.Context, timeframe models.Timeframe) error
	List(ctx context.Context) ([]models.Timeframe, error)
	Get(ctx context.Context, id int32) (*models.Timeframe, error)
}

var (
	timeframeColumns = []string{
		"id",
		"acronym",
		"name",
		"seconds",
		"enabled",
		`"group"`,
	}
	timeframePrimaryKeys = []string{"id"}
	timeframeTableName   = "timeframes"
	timeframeTableSchema = `
		CREATE TABLE IF NOT EXISTS timeframes (
			id        BIGINT       PRIMARY KEY,
			acronym   VARCHAR(8)   NOT NULL UNIQUE,
			name      VARCHAR(255) NOT NULL UNIQUE,
			seconds   BIGINT       NOT NULL DEFAULT 0,
			enabled   BOOLEAN      NOT NULL DEFAULT true,
			"group"   VARCHAR(32)  NOT NULL DEFAULT ''
		);
	`
)

func NewTimeframeRepository(serviceName string, client *postgres.PostgresClient) TimeframeRepository {
	repo := TimeframeRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Timeframe]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   timeframeTableName,
			Columns:     timeframeColumns,
			PrimaryKeys: timeframePrimaryKeys,
			TableSchema: timeframeTableSchema,
		},
		logger: logrus.WithField("repository", timeframeTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *TimeframeRepositoryImpl) CreateOrUpdate(ctx context.Context, timeframe models.Timeframe) error {
	return r.repo.CreateOrUpdate(ctx, timeframe)
}

func (r *TimeframeRepositoryImpl) List(ctx context.Context) ([]models.Timeframe, error) {
	var timeframes []models.Timeframe
	if err := r.repo.List(ctx, postgres.Fields{"enabled": true}, &timeframes); err != nil {
		return nil, err
	}
	return timeframes, nil
}

func (r *TimeframeRepositoryImpl) Get(ctx context.Context, id int32) (*models.Timeframe, error) {
	var timeframe models.Timeframe
	if err := r.repo.Get(ctx, postgres.Fields{"id": id, "enabled": true}, &timeframe); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &timeframe, nil
}
