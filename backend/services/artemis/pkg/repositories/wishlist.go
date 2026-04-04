package repositories

//go:generate mockgen -source=wishlist.go -destination=wishlist_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
)

type WishlistRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Wishlist]
	logger *logrus.Entry
}

type WishlistRepository interface {
	Create(ctx context.Context, wishlist models.Wishlist) error
}

var (
	wishlistColumns = []string{
		"id",
		"email",
		"created_at",
	}
	wishlistPrimaryKeys = []string{"id"}
	wishlistTableName   = "wishlists"
	wishlistTableSchema = `
		CREATE TABLE IF NOT EXISTS wishlists (
			id         UUID         PRIMARY KEY,
			email      VARCHAR(255) NOT NULL UNIQUE,
			created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
)

func NewWishlistRepository(serviceName string, client *postgres.PostgresClient) WishlistRepository {
	repo := WishlistRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Wishlist]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   wishlistTableName,
			Columns:     wishlistColumns,
			PrimaryKeys: wishlistPrimaryKeys,
			TableSchema: wishlistTableSchema,
		},
		logger: logrus.WithField("repository", wishlistTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *WishlistRepositoryImpl) Create(ctx context.Context, wishlist models.Wishlist) error {
	query := `
		INSERT INTO wishlists (id, email, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (email) DO NOTHING
	`
	_, err := r.repo.Client.Exec(ctx, query, wishlist.Id, wishlist.Email, wishlist.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}
