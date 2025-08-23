package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/sirupsen/logrus"
)

type BrokerRepositoryImpl struct {
	repo   *postgres.RepoImpl[models.Broker]
	logger *logrus.Entry
}

type BrokerRepository interface {
	Create(ctx context.Context, broker models.Broker) error
	List(ctx context.Context) ([]models.Broker, error)
	GetById(ctx context.Context, id int64) (*models.Broker, error)
}

var (
	BrokerColumns     = []string{"id", "name", "created_at"}
	BrokerPrimaryKeys = []string{"id"}
	BrokerTableName   = "brokers"
	BrokerTableSchema = `
		CREATE TABLE IF NOT EXISTS brokers (
			id BIGINT PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		);
	`
)

func NewBrokerRepository(serviceName string, client *postgres.PostgresClient) BrokerRepository {
	repo := BrokerRepositoryImpl{
		repo: &postgres.RepoImpl[models.Broker]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   BrokerTableName,
			Columns:     BrokerColumns,
			PrimaryKeys: BrokerPrimaryKeys,
			TableSchema: BrokerTableSchema,
		},
		logger: logrus.WithField("repository", BrokerTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

// Create creates a new broker
func (r *BrokerRepositoryImpl) Create(ctx context.Context, broker models.Broker) error {
	return r.repo.Create(ctx, broker)
}

// List returns all brokers
func (r *BrokerRepositoryImpl) List(ctx context.Context) ([]models.Broker, error) {
	var brokers []models.Broker
	if err := r.repo.List(ctx, postgres.Fields{}, &brokers); err != nil {
		return nil, err
	}
	return brokers, nil
}

// GetById returns a broker by id
func (r *BrokerRepositoryImpl) GetById(ctx context.Context, id int64) (*models.Broker, error) {
	var broker models.Broker
	if err := r.repo.Get(ctx, postgres.Fields{"id": id}, &broker); err != nil {
		return nil, err
	}
	return &broker, nil
}
