package config

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	GrpcServer configs.GrpcServerConfig `envconfig:"grpc_server"`
	HttpServer configs.HttpServerConfig `envconfig:"http_server"`
	Logger     configs.LoggerConfig     `envconfig:"logger"`
	Postgres   configs.PostgresConfig   `envconfig:"postgres"`
	Redis      configs.RedisConfig      `envconfig:"redis"`
	Ingester   IngesterConfig           `envconfig:"athena_ingester"`
	App        configs.AppConfig        `envconfig:"app"`
	Artemis    ArtemisConfig            `envconfig:"artemis"`
}

type ArtemisConfig struct {
	GrpcHost string `envconfig:"grpc_host"`
}

type IngesterConfig struct {
	FlushInterval  time.Duration `envconfig:"flush_interval"`
	FlushBatchSize int           `envconfig:"flush_batch_size"`
	StreamKey      string        `envconfig:"stream_key"`
	ConsumerGroup  string        `envconfig:"consumer_group"`
	ConsumerName   string        `envconfig:"consumer_name"`
	StreamMaxLen   int64         `envconfig:"stream_max_len"`
}

func NewConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}
	return cfg, nil
}
