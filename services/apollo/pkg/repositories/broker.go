package repositories

//go:generate mockgen -source=broker.go -destination=broker_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/sirupsen/logrus"
)

type BrokerRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Broker]
	logger *logrus.Entry
}

type BrokerRepository interface {
	CreateOrUpdate(ctx context.Context, broker models.Broker) error
	Get(ctx context.Context, id int32) (*models.Broker, error)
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

func NewBrokerRepository(serviceName string, client *postgres.PostgresClient) BrokerRepository {
	repo := BrokerRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Broker]{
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

func (r *BrokerRepositoryImpl) CreateOrUpdate(ctx context.Context, broker models.Broker) error {
	return r.repo.CreateOrUpdate(ctx, broker)
}

func (r *BrokerRepositoryImpl) Get(ctx context.Context, id int32) (*models.Broker, error) {
	var broker models.Broker
	if err := r.repo.Get(ctx, postgres.Fields{"id": id}, &broker); err != nil {
		if err == postgres.ErrRecordNotFound {
			return nil, pkg.ErrBrokerNotFound
		}
		return nil, err
	}
	return &broker, nil
}

func (r *BrokerRepositoryImpl) List(ctx context.Context) ([]models.Broker, error) {
	var brokers []models.Broker
	err := r.repo.List(ctx, postgres.Fields{}, &brokers)
	return brokers, err
}
