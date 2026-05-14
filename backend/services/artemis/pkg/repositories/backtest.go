package repositories

//go:generate mockgen -source=backtest.go -destination=backtest_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type BacktestRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Backtest]
	logger *logrus.Entry
}

// BacktestRepository scopes every read/write to a user_id. List/Get/
// Delete reject (or simply miss) rows owned by other users — server-
// side enforcement so a stray frontend can't request another user's
// backtests by guessing IDs.
type BacktestRepository interface {
	Create(ctx context.Context, backtest models.Backtest) error
	List(ctx context.Context, userId int32) ([]models.Backtest, error)
	Get(ctx context.Context, id int32, userId int32) (*models.Backtest, error)
	Delete(ctx context.Context, id int32, userId int32) error
}

var (
	backtestColumns = []string{
		"id",
		"user_id",
		"parameters",
		"candlestick_selector",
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
			id                   INTEGER       PRIMARY KEY,
			user_id              INTEGER       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			parameters           JSONB         NOT NULL,
			candlestick_selector JSONB         NOT NULL DEFAULT '{}',
			signals              JSONB         NOT NULL DEFAULT '[]',
			orders               JSONB         NOT NULL DEFAULT '[]',
			positions            JSONB         NOT NULL DEFAULT '[]',
			candlesticks         JSONB         NOT NULL DEFAULT '[]',
			cash                 DECIMAL(20,8) NOT NULL DEFAULT 0,
			created_at           TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS backtests_user_id_idx ON backtests(user_id);
		ALTER TABLE backtests ADD COLUMN IF NOT EXISTS candlestick_selector JSONB NOT NULL DEFAULT '{}';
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

// backtestListPageSize caps a single ListBacktests response. Each row
// can carry MBs of JSONB (candles + signals + positions), so an
// unbounded list against a heavy user would OOM the API.
const backtestListPageSize = 100

func (r *BacktestRepositoryImpl) List(ctx context.Context, userId int32) ([]models.Backtest, error) {
	var backtests []models.Backtest
	if err := r.repo.ListPaged(ctx, postgres.Fields{"user_id": userId}, "created_at", true, backtestListPageSize, 0, &backtests); err != nil {
		return nil, err
	}
	return backtests, nil
}

func (r *BacktestRepositoryImpl) Get(ctx context.Context, id int32, userId int32) (*models.Backtest, error) {
	var backtest models.Backtest
	if err := r.repo.Get(ctx, postgres.Fields{
		"id":      id,
		"user_id": userId,
	}, &backtest); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrBacktestNotFound
		}
		return nil, err
	}
	return &backtest, nil
}

func (r *BacktestRepositoryImpl) Delete(ctx context.Context, id int32, userId int32) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id, "user_id": userId})
}
