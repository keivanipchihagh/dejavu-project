package repositories

//go:generate mockgen -source=alert.go -destination=alert_mock.go -package=repositories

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

type AlertRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Alert]
	logger *logrus.Entry
}

// AlertRepository scopes every read/write to a user_id. Same rationale
// as BacktestRepository.
type AlertRepository interface {
	Create(ctx context.Context, alert models.Alert) error
	List(ctx context.Context, userId int32, active *bool) ([]models.Alert, error)
	Get(ctx context.Context, id uuid.UUID, userId int32) (*models.Alert, error)
	Update(ctx context.Context, alert models.Alert) error
	Delete(ctx context.Context, id uuid.UUID, userId int32) error
}

var (
	alertColumns = []string{
		"id",
		"user_id",
		"strategy_id",
		"broker_id",
		"market_id",
		"timeframe_id",
		"parameters",
		"active",
	}
	alertPrimaryKeys = []string{"id"}
	alertTableName   = "alerts"
	alertTableSchema = `
		CREATE TABLE IF NOT EXISTS alerts (
			id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id      INTEGER     NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			strategy_id  VARCHAR(64) NOT NULL,
			broker_id    INTEGER     NOT NULL,
			market_id    INTEGER     NOT NULL,
			timeframe_id INTEGER     NOT NULL,
			parameters   JSONB       NOT NULL DEFAULT '{}',
			active       BOOLEAN     NOT NULL DEFAULT TRUE
		);
		CREATE INDEX IF NOT EXISTS alerts_user_id_idx ON alerts(user_id);
	`
)

func NewAlertRepository(serviceName string, client *postgres.PostgresClient) AlertRepository {
	repo := AlertRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Alert]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   alertTableName,
			Columns:     alertColumns,
			PrimaryKeys: alertPrimaryKeys,
			TableSchema: alertTableSchema,
		},
		logger: logrus.WithField("repository", alertTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *AlertRepositoryImpl) Create(ctx context.Context, alert models.Alert) error {
	return r.repo.Create(ctx, alert)
}

func (r *AlertRepositoryImpl) List(ctx context.Context, userId int32, active *bool) ([]models.Alert, error) {
	var alerts []models.Alert
	fields := postgres.Fields{"user_id": userId}
	if active != nil {
		fields["active"] = *active
	}
	if err := r.repo.List(ctx, fields, &alerts); err != nil {
		return nil, err
	}
	return alerts, nil
}

func (r *AlertRepositoryImpl) Get(ctx context.Context, id uuid.UUID, userId int32) (*models.Alert, error) {
	var alert models.Alert
	if err := r.repo.Get(ctx, postgres.Fields{"id": id, "user_id": userId}, &alert); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pkg.ErrAlertNotFound
		}
		return nil, err
	}
	return &alert, nil
}

func (r *AlertRepositoryImpl) Update(ctx context.Context, alert models.Alert) error {
	return r.repo.CreateOrUpdate(ctx, alert)
}

func (r *AlertRepositoryImpl) Delete(ctx context.Context, id uuid.UUID, userId int32) error {
	return r.repo.Delete(ctx, postgres.Fields{"id": id, "user_id": userId})
}
