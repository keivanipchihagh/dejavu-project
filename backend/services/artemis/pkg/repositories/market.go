package repositories

//go:generate mockgen -source=market.go -destination=market_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type MarketRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Market]
	logger *logrus.Entry
}

type MarketRepository interface {
	CreateOrUpdate(ctx context.Context, market models.Market) error
	List(ctx context.Context) ([]models.Market, error)
	ListByBroker(ctx context.Context, brokerId int32) ([]models.Market, error)
	Get(ctx context.Context, id int32) (*models.Market, error)
}

var (
	marketColumns = []string{
		"id",
		"broker_id",
		"symbol",
		"base",
		"enabled",
	}
	marketPrimaryKeys = []string{"id"}
	marketTableName   = "markets"
	marketTableSchema = `
		CREATE TABLE IF NOT EXISTS markets (
			id        BIGINT      PRIMARY KEY,
			broker_id INTEGER     NOT NULL,
			symbol    VARCHAR(16) NOT NULL,
			base      VARCHAR(8)  NOT NULL,
			enabled   BOOLEAN     NOT NULL DEFAULT false,
			UNIQUE    (broker_id, symbol, base)
		);
	`
)

func NewMarketRepository(serviceName string, client *postgres.PostgresClient) MarketRepository {
	repo := MarketRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Market]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   marketTableName,
			Columns:     marketColumns,
			PrimaryKeys: marketPrimaryKeys,
			TableSchema: marketTableSchema,
		},
		logger: logrus.WithField("repository", marketTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *MarketRepositoryImpl) CreateOrUpdate(ctx context.Context, market models.Market) error {
	return r.repo.CreateOrUpdate(ctx, market)
}

func (r *MarketRepositoryImpl) Get(ctx context.Context, id int32) (*models.Market, error) {
	var market models.Market
	if err := r.repo.Get(ctx, postgres.Fields{"id": id, "enabled": true}, &market); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &market, nil
}

func (r *MarketRepositoryImpl) List(ctx context.Context) ([]models.Market, error) {
	var markets []models.Market
	err := r.repo.List(ctx, postgres.Fields{"enabled": true}, &markets)
	return markets, err
}

func (r *MarketRepositoryImpl) ListByBroker(ctx context.Context, brokerId int32) ([]models.Market, error) {
	var markets []models.Market
	err := r.repo.List(ctx, postgres.Fields{"enabled": true, "broker_id": brokerId}, &markets)
	return markets, err
}
