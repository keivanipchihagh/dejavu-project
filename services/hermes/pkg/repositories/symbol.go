package repositories

//go:generate mockgen -source=symbol.go -destination=mocks/symbol_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/hermes/pkg/models"
	"github.com/sirupsen/logrus"
)

type SymbolRepoImpl struct {
	repo   *postgres.RepoImpl[models.Symbol]
	logger *logrus.Entry
}

type SymbolRepo interface {
	CreateOrUpdate(ctx context.Context, symbol models.Symbol) error
	List(ctx context.Context) ([]models.Symbol, error)
	Get(ctx context.Context, id int32) (models.Symbol, error)
}

var (
	symbolColumns = []string{
		"id", "name",
	}
	symbolPrimaryKeys = []string{"id"}
	symbolTableName   = "symbols"
	symbolTableSchema = `
		CREATE TABLE IF NOT EXISTS symbols (
			id BIGINT PRIMARY KEY,
			name VARCHAR(255) NOT NULL UNIQUE
		);
	`
)

func NewSymbolRepo(serviceName string, client *postgres.PostgresClient) SymbolRepo {
	repo := SymbolRepoImpl{
		repo: &postgres.RepoImpl[models.Symbol]{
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

func (r *SymbolRepoImpl) CreateOrUpdate(ctx context.Context, symbol models.Symbol) error {
	return r.repo.CreateOrUpdate(ctx, symbol)
}

func (r *SymbolRepoImpl) Get(ctx context.Context, id int32) (models.Symbol, error) {
	var broker models.Symbol
	err := r.repo.Get(ctx, postgres.Fields{"id": id}, &broker)
	return broker, err
}

func (r *SymbolRepoImpl) List(ctx context.Context) ([]models.Symbol, error) {
	var symbols []models.Symbol
	err := r.repo.List(ctx, postgres.Fields{}, &symbols)
	return symbols, err
}
