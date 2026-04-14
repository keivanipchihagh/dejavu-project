package repositories

//go:generate mockgen -source=symbol.go -destination=symbol_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type SymbolRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Symbol]
	logger *logrus.Entry
}

type SymbolRepository interface {
	CreateOrUpdate(ctx context.Context, symbol models.Symbol) error
	List(ctx context.Context) ([]models.Symbol, error)
	Get(ctx context.Context, id int32) (*models.Symbol, error)
}

var (
	symbolColumns = []string{
		"id",
		"acronym",
		"name",
		"enabled",
	}
	symbolPrimaryKeys = []string{"id"}
	symbolTableName   = "symbols"
	symbolTableSchema = `
		CREATE TABLE IF NOT EXISTS symbols (
			id      BIGINT      PRIMARY KEY,
			acronym VARCHAR(8)  NOT NULL UNIQUE,
			name    VARCHAR(16) NOT NULL UNIQUE,
			enabled BOOLEAN     NOT NULL DEFAULT false
		);
	`
)

func NewSymbolRepository(serviceName string, client *postgres.PostgresClient) SymbolRepository {
	repo := SymbolRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Symbol]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   symbolTableName,
			Columns:     symbolColumns,
			PrimaryKeys: symbolPrimaryKeys,
			TableSchema: symbolTableSchema,
		},
		logger: logrus.WithField("repository", symbolTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *SymbolRepositoryImpl) CreateOrUpdate(ctx context.Context, symbol models.Symbol) error {
	return r.repo.CreateOrUpdate(ctx, symbol)
}

func (r *SymbolRepositoryImpl) Get(ctx context.Context, id int32) (*models.Symbol, error) {
	var symbol models.Symbol
	if err := r.repo.Get(ctx, postgres.Fields{"id": id, "enabled": true}, &symbol); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &symbol, nil
}

func (r *SymbolRepositoryImpl) List(ctx context.Context) ([]models.Symbol, error) {
	var symbols []models.Symbol
	err := r.repo.List(ctx, postgres.Fields{"enabled": true}, &symbols)
	return symbols, err
}
