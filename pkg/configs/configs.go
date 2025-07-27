package configs

type Config struct {
	Kafka      KafkaConfigs     `envconfig:"kafka"`
	redis      RedisConfig      `envconfig:"redis"`
	Postgres   PostgresConfig   `envconfig:"postgres"`
	Logger     LoggerConfig     `envconfig:"logger"`
	Prometheus PrometheusConfig `envconfig:"prometheus"`
}

type KafkaConfigs struct {
	BootstrapServers       string `envconfig:"bootstrap_servers"`
	SecurityProtocol       string `envconfig:"security_protocol"`
	GroupId                string `envconfig:"group_id"`
	AutoOffsetReset        string `envconfig:"auto_offset_reset"`
	EnableAutoCommit       bool   `envconfig:"enable_auto_commit"`
	AutoCommitIntervalms   int    `envconfig:"auto_commit_interval_ms"`
	Topic                  string `yaml:"topic"`
	LingerMS               int    `envconfig:"linger_ms"`
	BatchSize              int    `envconfig:"batch_size"`
	QueueBufMaxMsg         int    `envconfig:"queue_buffering_max_messages"`
	QueueBufMaxKbytes      int    `envconfig:"queue_buffering_max_kbytes"`
	QueueBufMaxMs          int    `envconfig:"queue_buffering_max_ms"`
	PoolSize               int    `envconfig:"pool_size"`
	EnablePoolSizeProducer string `envconfig:"enable_pool_size_producer"`
}

type PostgresConfig struct {
	Host     string `envconfig:"host"`
	Port     int    `envconfig:"port"`
	Username string `envconfig:"username"`
	Password string `envconfig:"password"`
	Database string `envconfig:"database"`
	SSLMode  string `envconfig:"sslmode"` // disable, require, verify-full, etc.
	MaxConns int32  `envconfig:"max_conns"`
	MinConns int32  `envconfig:"min_conns"`
}

type LoggerConfig struct {
	Level  string `envconfig:"level"`  // "debug", "info", "warn", "error"
	Format string `envconfig:"format"` // "json" or "text"
}

type PrometheusConfig struct {
	Port int32 `envconfig:"port"`
}

type RedisConfig struct {
	Host     string `envconfig:"host"`
	Port     string `envconfig:"port"`
	PoolSize int    `envconfig:"pool_size"`
	DB       int    `envconfig:"db"`
	Password string `envconfig:"password"`
}
