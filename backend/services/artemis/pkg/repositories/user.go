package repositories

//go:generate mockgen -source=user.go -destination=user_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/sirupsen/logrus"
)

type UserRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.User]
	logger *logrus.Entry
}

type UserRepository interface {
	Create(ctx context.Context, user models.User) error
	GetByEmail(ctx context.Context, email string) (*models.User, error)
}

var (
	userColumns = []string{
		"id",
		"first_name",
		"last_name",
		"email",
		"password_hash",
		"created_at",
	}
	userPrimaryKeys = []string{"id"}
	userTableName   = "users"
	userTableSchema = `
		CREATE TABLE IF NOT EXISTS users (
			id            SERIAL       PRIMARY KEY,
			first_name    VARCHAR(255) NOT NULL,
			last_name     VARCHAR(255) NOT NULL,
			email         VARCHAR(255) NOT NULL UNIQUE,
			password_hash VARCHAR(255) NOT NULL,
			created_at    TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`
)

func NewUserRepository(serviceName string, client *postgres.PostgresClient) UserRepository {
	repo := UserRepositoryImpl{
		repo: &postgres.RepositoryImpl[models.User]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   userTableName,
			Columns:     userColumns,
			PrimaryKeys: userPrimaryKeys,
			TableSchema: userTableSchema,
		},
		logger: logrus.WithField("repository", userTableName),
	}
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user models.User) error {
	return r.repo.Create(ctx, user)
}

func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.repo.Get(ctx, postgres.Fields{"email": email}, &user); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
