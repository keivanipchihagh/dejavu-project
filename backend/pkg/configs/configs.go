package configs

import "time"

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

type PostgresConfig struct {
	Host     string `envconfig:"host"`
	Port     int    `envconfig:"port"`
	Username string `envconfig:"username"`
	Password string `envconfig:"password"`
	Database string `envconfig:"database"`
	SSLMode  string `envconfig:"sslmode"`
	MaxConns int32  `envconfig:"max_conns"`
	MinConns int32  `envconfig:"min_conns"`
}

type LoggerConfig struct {
	Level  string `envconfig:"level"`
	Format string `envconfig:"format"`
}

type PrometheusConfig struct {
	Port int `envconfig:"port"`
}

type RedisConfig struct {
	Host     string `envconfig:"host"`
	Port     int    `envconfig:"port"`
	Database int    `envconfig:"database"`
	PoolSize int    `envconfig:"pool_size"`
	Password string `envconfig:"password"`
}

type GrpcServerConfig struct {
	Port int `envconfig:"port"`
	// RequestTimeout caps every unary RPC server-side. Zero disables.
	// Clients cannot extend this — the server replaces any inbound
	// deadline with its own.
	RequestTimeout time.Duration `envconfig:"request_timeout" default:"30s"`
}

type HttpServerConfig struct {
	Port int `envconfig:"port"`
	// RequestTimeout caps every HTTP request server-side. Zero disables.
	// Clients cannot extend this — the server enforces its own deadline
	// independent of anything carried in the request.
	RequestTimeout time.Duration `envconfig:"request_timeout" default:"30s"`
	// MaxBodyBytes caps inbound request body size in bytes. 0 disables.
	// Default 1 MiB covers normal API traffic comfortably; optimization
	// payloads (parameter grids) are kilobytes, not megabytes.
	MaxBodyBytes int64 `envconfig:"max_body_bytes" default:"1048576"`
	// AllowedOrigins is the CORS allowlist. Comma-separated; literal "*"
	// allows any origin (development only). Empty disables CORS for
	// every cross-origin request (same-origin still works).
	AllowedOrigins []string `envconfig:"allowed_origins" default:""`
}

type AppConfig struct {
	Version string `envconfig:"app_version"`
}

type JwtConfig struct {
	SecretKey       string        `envconfig:"secret_key"`
	AccessTokenTTL  time.Duration `envconfig:"access_token_ttl"`
	RefreshTokenTTL time.Duration `envconfig:"refresh_token_ttl"`
	Issuer          string        `envconfig:"issuer"`
	Audience        string        `envconfig:"audience"`
}
