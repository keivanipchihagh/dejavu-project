package repositories

//go:generate mockgen -source=interval.go -destination=interval_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/sirupsen/logrus"
)

type IntervalRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Interval]
	logger *logrus.Entry
}

type IntervalRepository interface {
	Create(ctx context.Context, interval models.Interval) error
	List(ctx context.Context) ([]models.Interval, error)
	GetById(ctx context.Context, id int64) (*models.Interval, error)
}

var (
	intervalColumns     = []string{"id", "name"}
	intervalPrimaryKeys = []string{"id"}
	intervalTableName   = "intervals"
	intervalTableSchema = `
		CREATE TABLE IF NOT EXISTS intervals (
			id BIGINT PRIMARY KEY,
			name VARCHAR(255) UNIQUE NOT NULL,
		);
	`
)

func NewIntervalRepository(serviceName string, client *postgres.PostgresClient) IntervalRepository {
	repo := IntervalRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Interval]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   intervalTableName,
			Columns:     intervalColumns,
			PrimaryKeys: intervalPrimaryKeys,
			TableSchema: intervalTableSchema,
		},
		logger: logrus.WithField("repository", intervalTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *IntervalRepositoryImpl) Create(ctx context.Context, interval models.Interval) error {
	return r.repo.Create(ctx, interval)
}

func (r *IntervalRepositoryImpl) List(ctx context.Context) ([]models.Interval, error) {
	var intervals []models.Interval
	if err := r.repo.List(ctx, postgres.Fields{}, &intervals); err != nil {
		return nil, err
	}
	return intervals, nil
}

func (r *IntervalRepositoryImpl) GetById(ctx context.Context, id int64) (*models.Interval, error) {
	var interval models.Interval
	if err := r.repo.Get(ctx, postgres.Fields{"id": id}, &interval); err != nil {
		return nil, err
	}
	return &interval, nil
}
