package repositories

import (
	"context"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/sirupsen/logrus"
)

type UserRepositoryImpl struct {
	repo   *postgres.RepoImpl[models.User]
	logger *logrus.Entry
}

type UserRepository interface {
	Create(ctx context.Context, user models.User) error
	List(ctx context.Context, conditions postgres.Fields) ([]models.User, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
}

var (
	userColumns     = []string{"id", "username", "password", "email", "first_name", "last_name", "created_at", "updated_at", "deleted_at"}
	userPrimaryKeys = []string{"id"}
	userTableName   = "users"
	userTableSchema = `
		CREATE TABLE IF NOT EXISTS users (
			id BIGINT PRIMARY KEY,
			username VARCHAR(255) NOT NULL,
			password VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			first_name VARCHAR(255) NOT NULL,
			last_name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP NULL
		);
	`
)

func NewUserRepository(serviceName string, client *postgres.PostgresClient) UserRepository {
	repo := UserRepositoryImpl{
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
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user models.User) error {
	return r.repo.Create(ctx, user)
}

func (r *UserRepositoryImpl) List(ctx context.Context, conditions postgres.Fields) ([]models.User, error) {
	var users []models.User
	err := r.repo.List(ctx, conditions, &users)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepositoryImpl) GetByID(ctx context.Context, id int64) (*models.User, error) {
	var user models.User
	err := r.repo.Get(ctx, postgres.Fields{"id": id}, &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
