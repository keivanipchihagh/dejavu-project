package repositories

//go:generate mockgen -source=walk_forward.go -destination=walk_forward_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type WalkForwardRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.WalkForward]
	logger *logrus.Entry
}

// WalkForwardRepository scopes every read/write to a user_id, matching
// the BacktestRepository / OptimizationRepository contract. Cross-user
// access returns ErrWalkForwardNotFound.
type WalkForwardRepository interface {
	Create(ctx context.Context, walkForward models.WalkForward) error
	List(ctx context.Context, userId int32) ([]models.WalkForward, error)
	Get(ctx context.Context, id int32, userId int32) (*models.WalkForward, error)
	Delete(ctx context.Context, id int32, userId int32) error
}

var (
	walkForwardColumns = []string{
		"id",
		"user_id",
		"strategy",
		"candlestick_selector",
		"config",
		"sample_rate",
		"segments",
		"created_at",
	}
	walkForwardPrimaryKeys = []string{"id"}
	walkForwardTableName   = "walk_forwards"
	walkForwardTableSchema = `
		CREATE TABLE IF NOT EXISTS walk_forwards (
			id                   INTEGER          PRIMARY KEY,
			user_id              INTEGER          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			strategy             JSONB,
			candlestick_selector JSONB            NOT NULL DEFAULT '{}',
			config               JSONB            NOT NULL DEFAULT '{}',
			sample_rate          DOUBLE PRECISION NOT NULL DEFAULT 1.0,
			segments             JSONB            NOT NULL DEFAULT '[]',
			created_at           TIMESTAMP        NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS walk_forwards_user_id_idx ON walk_forwards(user_id);
	`
)

func NewWalkForwardRepository(serviceName string, client *postgres.PostgresClient) WalkForwardRepository {
	repo := WalkForwardRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.WalkForward]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   walkForwardTableName,
			Columns:     walkForwardColumns,
			PrimaryKeys: walkForwardPrimaryKeys,
			TableSchema: walkForwardTableSchema,
		},
		logger: logrus.WithField("repository", walkForwardTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *WalkForwardRepositoryImpl) Create(ctx context.Context, walkForward models.WalkForward) error {
	return r.repo.Create(ctx, walkForward)
}

// walkForwardListPageSize caps a single ListWalkForwards response.
// Each row's `segments` JSONB embeds full child Optimization +
// Backtest blobs (per design decision to preserve drill-down) so an
// unbounded list would dwarf the optimization OOM risk.
const walkForwardListPageSize = 100

func (r *WalkForwardRepositoryImpl) List(ctx context.Context, userId int32) ([]models.WalkForward, error) {
	var walkForwards []models.WalkForward
	if err := r.repo.ListPaged(ctx, postgres.Fields{"user_id": userId}, "created_at", true, walkForwardListPageSize, 0, &walkForwards); err != nil {
		return nil, err
	}
	return walkForwards, nil
}

func (r *WalkForwardRepositoryImpl) Get(ctx context.Context, id int32, userId int32) (*models.WalkForward, error) {
	var walkForward models.WalkForward
	if err := r.repo.Get(ctx, postgres.Fields{
		"id":      id,
		"user_id": userId,
	}, &walkForward); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrWalkForwardNotFound
		}
		return nil, err
	}
	return &walkForward, nil
}

func (r *WalkForwardRepositoryImpl) Delete(ctx context.Context, id int32, userId int32) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id, "user_id": userId})
}
