package postgres

import (
	"context"
	"fmt"

	"github.com/dejavu-project/pkg/configs"
	"github.com/jackc/pgx/v4/pgxpool"
)

type PostgresClient struct {
	*pgxpool.Pool
}

func NewPostgresClient(ctx context.Context, cfg configs.PostgresConfig) (*PostgresClient, error) {
	// build connection string
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)

	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Configure pool
	config.MaxConns = cfg.MaxConns
	config.MinConns = cfg.MinConns

	// Create the connection pool
	pool, err := pgxpool.ConnectConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Perform a healthcheck to ensure the connection is valid
	if err := pool.Ping(ctx); err != nil {
		pool.Close() // Clean up on failure
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresClient{pool}, nil
}

func (pc *PostgresClient) HealthCheck(ctx context.Context) error {
	return pc.Pool.Ping(ctx)
}

func (pc *PostgresClient) Close() {
	pc.Pool.Close()
}
