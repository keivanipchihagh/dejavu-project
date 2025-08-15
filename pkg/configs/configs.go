package configs

import (
	"fmt"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

// Config aggregates the configuration for all major subsystems.
// Each field corresponds to a subsystem's configuration.
type Config struct {
	Version string `envconfig:"version"`

	Kafka      KafkaConfig      `envconfig:"kafka"`       // Kafka client configuration
	Redis      RedisConfig      `envconfig:"redis"`       // Redis client configuration
	Postgres   PostgresConfig   `envconfig:"postgres"`    // PostgreSQL database configuration
	Logger     LoggerConfig     `envconfig:"logger"`      // Logger configuration
	Prometheus PrometheusConfig `envconfig:"prometheus"`  // Prometheus metrics configuration
	GrpcServer GrpcServerConfig `envconfig:"grpc_server"` // Grpc server configuration
	HttpServer HttpServerConfig `envconfig:"http_server"` // Http server configuration
}

// KafkaConfig contains configuration settings for connecting to Kafka.
type KafkaConfig struct {
	BootstrapServers       []string `envconfig:"bootstrap_servers"`
	SecurityProtocol       string   `envconfig:"security_protocol"`
	GroupID                string   `envconfig:"group_id"`
	AutoOffsetReset        string   `envconfig:"auto_offset_reset"`
	EnableAutoCommit       bool     `envconfig:"enable_auto_commit"`
	AutoCommitIntervalMs   int      `envconfig:"auto_commit_interval_ms"`
	Topic                  string   `envconfig:"topic"`
	LingerMs               int      `envconfig:"linger_ms"`
	BatchSize              int      `envconfig:"batch_size"`
	QueueBufferMaxMessages int      `envconfig:"queue_buffering_max_messages"`
	QueueBufferMaxKBytes   int      `envconfig:"queue_buffering_max_kbytes"`
	QueueBufferMaxMs       int      `envconfig:"queue_buffering_max_ms"`
	PoolSize               int      `envconfig:"pool_size"`
	EnablePoolSizeProducer bool     `envconfig:"enable_pool_size_producer"`
	StatisticsIntervalMs   int      `envconfig:"statistics_interval_ms"`
}

// PostgresConfig contains configuration for connecting to a PostgreSQL database.
type PostgresConfig struct {
	Host     string `envconfig:"host"`
	Port     int    `envconfig:"port"`
	Username string `envconfig:"username"`
	Password string `envconfig:"password"`
	Database string `envconfig:"database"`
	SSLMode  string `envconfig:"sslmode"` // SSL mode ("disable", "require", "verify-full", etc.)
	MaxConns int32  `envconfig:"max_conns"`
	MinConns int32  `envconfig:"min_conns"`
}

// LoggerConfig defines logging behavior and output format.
type LoggerConfig struct {
	Level  string `envconfig:"level"`  // "debug", "info", "warn", "error"
	Format string `envconfig:"format"` // Output format: "json" or "text"
}

// PrometheusConfig defines the configuration for the Prometheus metrics endpoint.
type PrometheusConfig struct {
	Port int `envconfig:"port"` // Port to expose Prometheus metrics on
}

// RedisConfig contains settings for connecting to a Redis server.
type RedisConfig struct {
	Host     string `envconfig:"host"`
	Port     int    `envconfig:"port"`
	Database int    `envconfig:"database"`
	PoolSize int    `envconfig:"pool_size"` // Size of the Redis connection pool
	Password string `envconfig:"password"`  // Redis password (optional)
}

// GrpcServerConfig contains configuration settings for the gRPC server.
type GrpcServerConfig struct {
	Address string `envconfig:"address"`
}

// HttpServerConfig contains configuration settings for the HTTP server.
type HttpServerConfig struct {
	Address string `envconfig:"address"`
}

func NewBaseConfigs() (*Config, error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("could not find .env file: %w", err)
	}

	// Parse environment variables into the Config struct
	config := &Config{}
	if err := envconfig.Process("", config); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	return config, nil
}
