package repositories

//go:generate mockgen -source=broker.go -destination=mocks/broker_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type BrokerRepoImpl struct {
	repo   *postgres.RepoImpl[models.Broker]
	logger *logrus.Entry
}

type BrokerRepo interface {
	CreateOrUpdate(ctx context.Context, broker models.Broker) error
	Get(ctx context.Context, id int32) (models.Broker, error)
	List(ctx context.Context) ([]models.Broker, error)
}

var (
	brokerColumns = []string{
		"id", "name",
	}
	brokerPrimaryKeys = []string{"id"}
	brokerTableName   = "brokers"
	brokerTableSchema = `
		CREATE TABLE IF NOT EXISTS brokers (
			id BIGINT PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE
		);
	`
)

func NewBrokerRepo(serviceName string, client *postgres.PostgresClient) BrokerRepo {
	repo := BrokerRepoImpl{
		repo: &postgres.RepoImpl[models.Broker]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   brokerTableName,
			Columns:     brokerColumns,
			PrimaryKeys: brokerPrimaryKeys,
			TableSchema: brokerTableSchema,
		},
		logger: logrus.WithField("repository", brokerTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *BrokerRepoImpl) CreateOrUpdate(ctx context.Context, broker models.Broker) error {
	return r.repo.CreateOrUpdate(ctx, broker)
}

func (r *BrokerRepoImpl) Get(ctx context.Context, id int32) (models.Broker, error) {
	var broker models.Broker
	err := r.repo.Get(ctx, postgres.Fields{"id": id}, &broker)
	return broker, err
}

func (r *BrokerRepoImpl) List(ctx context.Context) ([]models.Broker, error) {
	var brokers []models.Broker
	err := r.repo.List(ctx, postgres.Fields{}, &brokers)
	return brokers, err
}
