package postgres

import (
	"context"
	"fmt"

	"github.com/dejavu-project/pkg/configs"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGXDatabase is a wrapper around pgxpool.Pool that provides a managed
// connection pool to a PostgreSQL database.
type PostgresClient struct {
	*pgxpool.Pool
}

// NewPostgresClient creates and initializes a new PostgresClient with a connection pool
// based on the provided configuration. It builds the connection string, configures the
// pool parameters, and performs a health check to ensure the database is reachable.
func NewPostgresClient(ctx context.Context, cfg configs.PostgresConfig) (*PostgresClient, error) {
	// Construct the PostgreSQL connection string
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)

	// Parse the connection string into a pgxpool.Config
	config, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Configure pool extra configurations
	config.MaxConns = cfg.MaxConns
	config.MinConns = cfg.MinConns

	// Establish the connection pool
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify connectivity with a ping
	if err := pool.Ping(ctx); err != nil {
		pool.Close() // Clean up if ping fails
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &PostgresClient{pool}, nil
}

// HealthCheck pings the PostgreSQL database to verify that the connection is alive.
// It returns an error if the database is unreachable or the connection is unhealthy.
func (pc *PostgresClient) HealthCheck(ctx context.Context) error {
	return pc.Pool.Ping(ctx)
}

// Close shuts down the PostgreSQL connection pool and releases all associated resources.
func (pc *PostgresClient) Close() {
	pc.Pool.Close()
}
