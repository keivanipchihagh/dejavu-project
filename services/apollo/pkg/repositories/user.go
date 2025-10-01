package repositories

//go:generate mockgen -source=user.go -destination=user_mock.go -package=repositories

import (
	"context"
	"errors"

	"github.com/dejavu-project/pkg/postgres"
	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/jackc/pgx/v4"
	"github.com/sirupsen/logrus"
)

type UserRepositoryImpl struct {
	repo   *postgres.RepositoryImpl[models.User]
	logger *logrus.Entry
}

type UserRepository interface {
	Create(ctx context.Context, user models.User) error
	List(ctx context.Context) ([]models.User, error)
	Get(ctx context.Context, id int64) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Authenticate(ctx context.Context, email, password string) (*models.User, error)
}

var (
	userColumns     = []string{"id", "password", "email", "first_name", "last_name", "created_at", "deleted_at"}
	userPrimaryKeys = []string{"id"}
	userTableName   = "users"
	userTableSchema = `
		CREATE TABLE IF NOT EXISTS users (
			id BIGINT PRIMARY KEY,
			password VARCHAR(255) NOT NULL,
			email VARCHAR(255) NOT NULL UNIQUE,
			first_name VARCHAR(255) NOT NULL,
			last_name VARCHAR(255) NOT NULL,
			created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
			deleted_at TIMESTAMP NULL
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
	// Initialize table
	if err := repo.repo.InitTable(context.Background()); err != nil {
		panic(err)
	}
	return &repo
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user models.User) error {
	return r.repo.Create(ctx, user)
}

func (r *UserRepositoryImpl) List(ctx context.Context) ([]models.User, error) {
	var users []models.User
	if err := r.repo.List(ctx, postgres.Fields{}, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepositoryImpl) Get(ctx context.Context, id int64) (*models.User, error) {
	var user models.User
	if err := r.repo.Get(ctx, postgres.Fields{
		"id": id,
	}, &user); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.repo.Get(ctx, postgres.Fields{
		"email": email,
	}, &user); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryImpl) Authenticate(ctx context.Context, email, password string) (*models.User, error) {
	var user models.User
	err := r.repo.Get(ctx, postgres.Fields{
		"email":    email,
		"password": password,
	}, &user)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}
