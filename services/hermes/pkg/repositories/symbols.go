package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
)

type Symbol struct {
	client *postgres.PostgresClient
}

type SymbolRepo interface {
	InitSchema(ctx context.Context) error
	Create(ctx context.Context, symbol *models.Symbol) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Symbol, error)
	GetBySymbol(ctx context.Context, symbol string) (*models.Symbol, error)
	GetByBrokerID(ctx context.Context, brokerID int) ([]*models.Symbol, error)
	GetAll(ctx context.Context) ([]*models.Symbol, error)
	Update(ctx context.Context, symbol *models.Symbol) error
	Delete(ctx context.Context, id int64) error
}

func NewSymbolRepo(client *postgres.PostgresClient) SymbolRepo {
	symbol := &Symbol{
		client: client,
	}
	if err := symbol.InitSchema(context.Background()); err != nil {
		panic(err)
	}
	return symbol
}

func (s *Symbol) InitSchema(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS symbols (
			id SERIAL PRIMARY KEY,
			broker_id INTEGER NOT NULL,
			symbol VARCHAR(255) NOT NULL,
			FOREIGN KEY (broker_id) REFERENCES brokers(id) ON DELETE CASCADE,
			UNIQUE(broker_id, symbol)
		)
	`
	_, err := s.client.Exec(ctx, query)
	return err
}

func (s *Symbol) Create(ctx context.Context, symbol *models.Symbol) (int64, error) {
	query := `
		INSERT INTO symbols (broker_id, symbol)
		VALUES ($1, $2)
		RETURNING id
	`
	var id int64
	err := s.client.QueryRow(ctx, query, symbol.BrokerID, symbol.Symbol).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Symbol) GetByID(ctx context.Context, id int64) (*models.Symbol, error) {
	query := `
		SELECT id, broker_id, symbol
		FROM symbols
		WHERE id = $1
	`
	var symbol models.Symbol
	err := s.client.QueryRow(ctx, query, id).Scan(&symbol.ID, &symbol.BrokerID, &symbol.Symbol)
	if err != nil {
		return nil, err
	}
	return &symbol, nil
}

func (s *Symbol) GetBySymbol(ctx context.Context, symbol string) (*models.Symbol, error) {
	query := `
		SELECT id, broker_id, symbol
		FROM symbols
		WHERE symbol = $1
	`
	var symbolModel models.Symbol
	err := s.client.QueryRow(ctx, query, symbol).Scan(&symbolModel.ID, &symbolModel.BrokerID, &symbolModel.Symbol)
	if err != nil {
		return nil, err
	}
	return &symbolModel, nil
}

func (s *Symbol) GetByBrokerID(ctx context.Context, brokerID int) ([]*models.Symbol, error) {
	query := `
		SELECT id, broker_id, symbol
		FROM symbols
		WHERE broker_id = $1
	`
	rows, err := s.client.Query(ctx, query, brokerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	symbols := []*models.Symbol{}
	for rows.Next() {
		var symbol models.Symbol
		err := rows.Scan(&symbol.ID, &symbol.BrokerID, &symbol.Symbol)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, &symbol)
	}
	return symbols, nil
}

func (s *Symbol) GetAll(ctx context.Context) ([]*models.Symbol, error) {
	query := `
		SELECT id, broker_id, symbol
		FROM symbols
	`
	rows, err := s.client.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	symbols := []*models.Symbol{}
	for rows.Next() {
		var symbol models.Symbol
		err := rows.Scan(&symbol.ID, &symbol.BrokerID, &symbol.Symbol)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, &symbol)
	}
	return symbols, nil
}

func (s *Symbol) Update(ctx context.Context, symbol *models.Symbol) error {
	query := `
		UPDATE symbols
		SET broker_id = $1, symbol = $2
		WHERE id = $3
	`
	_, err := s.client.Exec(ctx, query, symbol.BrokerID, symbol.Symbol, symbol.ID)
	return err
}

func (s *Symbol) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM symbols
		WHERE id = $1
	`
	_, err := s.client.Exec(ctx, query, id)
	return err
}
