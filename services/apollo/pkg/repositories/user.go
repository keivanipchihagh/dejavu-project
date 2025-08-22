package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/sirupsen/logrus"
)

type User struct {
	repo   *postgres.RepoImpl[models.User]
	logger *logrus.Entry
}

var (
	userColumns     = []string{"id", "username", "email", "first_name", "last_name", "created_at", "updated_at", "deleted_at"}
	userPrimaryKeys = []string{"id"}
	userTableName   = "users"
	userTableSchema = `
		CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(255) PRIMARY KEY,
			username VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			first_name VARCHAR(255) NOT NULL,
			last_name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP NULL
		);
	`
)

type UserRepo interface {
	Create(ctx context.Context, user models.User) (*models.User, error)
	List(ctx context.Context, conditions postgres.Fields) ([]models.User, error)
}

func NewUserRepo(serviceName string, client *postgres.PostgresClient) UserRepo {
	return &User{
		repo: &postgres.RepoImpl[models.User]{
			ServiceName: serviceName,
			Client:      client,
			TableName:   userTableName,
			Columns:     userColumns,
			PrimaryKeys: userPrimaryKeys,
			TableSchema: userTableSchema,
		},
		logger: logrus.WithField("repository", userTableName),
	}
}

func (r *User) Create(ctx context.Context, user models.User) (*models.User, error) {
	return r.repo.Create(ctx, user)
}

func (r *User) List(ctx context.Context, conditions postgres.Fields) ([]models.User, error) {
	var users []models.User
	err := r.repo.List(ctx, conditions, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}
