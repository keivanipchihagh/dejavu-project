package configs

import "time"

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
	Host string `envconfig:"host"`
	Port int    `envconfig:"port"`
}

// HttpServerConfig contains configuration settings for the HTTP server.
type HttpServerConfig struct {
	Host string `envconfig:"host"`
	Port int    `envconfig:"port"`
}

// JwtConfig contains configuration settings for JWT authentication.
type JwtConfig struct {
	SecretKey       string        `envconfig:"secret_key"`
	AccessTokenTTL  time.Duration `envconfig:"access_token_ttl"`
	RefreshTokenTTL time.Duration `envconfig:"refresh_token_ttl"`
	Issuer          string        `envconfig:"issuer"`
	Audience        string        `envconfig:"audience"`
}
