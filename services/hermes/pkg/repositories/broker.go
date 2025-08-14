package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

type Broker struct {
	client *postgres.PostgresClient
}

type BrokerRepo interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, broker *models.Broker) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Broker, error)
	GetByName(ctx context.Context, name string) (*models.Broker, error)
	GetAll(ctx context.Context) ([]*models.Broker, error)
	Update(ctx context.Context, broker *models.Broker) error
	Delete(ctx context.Context, id int64) error
}

func NewBrokerRepo(client *postgres.PostgresClient) BrokerRepo {
	broker := &Broker{
		client: client,
	}
	if err := broker.InitSchema(context.Background()); err != nil {
		panic(err)
	}
	return broker
}

func (b *Broker) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS brokers (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE
		)
	`
	_, err := b.client.Exec(ctx, query)
	return err
}

func (b *Broker) Create(ctx context.Context, broker *models.Broker) (int64, error) {
	query := `
		INSERT INTO brokers (name)
		VALUES ($1)
		RETURNING id
	`
	var id int64
	err := b.client.QueryRow(ctx, query, broker.Name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (b *Broker) GetByID(ctx context.Context, id int64) (*models.Broker, error) {
	query := `
		SELECT id, name
		FROM brokers
		WHERE id = $1
	`
	var broker models.Broker
	err := b.client.QueryRow(ctx, query, id).Scan(&broker.ID, &broker.Name)
	if err != nil {
		return nil, err
	}
	return &broker, nil
}

func (b *Broker) GetByName(ctx context.Context, name string) (*models.Broker, error) {
	query := `
		SELECT id, name
		FROM brokers
		WHERE name = $1
	`
	var broker models.Broker
	err := b.client.QueryRow(ctx, query, name).Scan(&broker.ID, &broker.Name)
	if err != nil {
		return nil, err
	}
	return &broker, nil
}

func (b *Broker) GetAll(ctx context.Context) ([]*models.Broker, error) {
	query := `
		SELECT id, name
		FROM brokers
	`
	rows, err := b.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	brokers := []*models.Broker{}
	for rows.Next() {
		var broker models.Broker
		err := rows.Scan(&broker.ID, &broker.Name)
		if err != nil {
			return nil, err
		}
		brokers = append(brokers, &broker)
	}
	return brokers, nil
}

func (b *Broker) Update(ctx context.Context, broker *models.Broker) error {
	query := `
		UPDATE brokers
		SET name = $1
		WHERE id = $2
	`
	_, err := b.client.Exec(ctx, query, broker.Name, broker.ID)
	return err
}

func (b *Broker) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM brokers
		WHERE id = $1
	`
	_, err := b.client.Exec(ctx, query, id)
	return err
}
