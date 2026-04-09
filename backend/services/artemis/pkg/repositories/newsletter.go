package repositories

//go:generate mockgen -source=newsletter.go -destination=newsletter_mock.go -package=repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/sirupsen/logrus"
)

type NewsletterRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.Newsletter]
	logger *logrus.Entry
}

type NewsletterRepository interface {
	Create(ctx context.Context, newsletter models.Newsletter) error
}

var (
	newsletterColumns = []string{
		"id",
		"email",
		"created_at",
	}
	newsletterPrimaryKeys = []string{"id"}
	newsletterTableName   = "newsletters"
	newsletterTableSchema = `
		CREATE TABLE IF NOT EXISTS newsletters (
			id         UUID         PRIMARY KEY,
			email      VARCHAR(255) NOT NULL UNIQUE,
			created_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
)

func NewNewsletterRepository(serviceName string, client *postgres.PostgresClient) NewsletterRepository {
	repo := NewsletterRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.Newsletter]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   newsletterTableName,
			Columns:     newsletterColumns,
			PrimaryKeys: newsletterPrimaryKeys,
			TableSchema: newsletterTableSchema,
		},
		logger: logrus.WithField("repository", newsletterTableName),
	}
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *NewsletterRepositoryImpl) Create(ctx context.Context, newsletter models.Newsletter) error {
	query := `
		INSERT INTO newsletters (id, email, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (email) DO NOTHING
	`
	_, err := r.repo.Client.Exec(ctx, query, newsletter.Id, newsletter.Email, newsletter.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}
