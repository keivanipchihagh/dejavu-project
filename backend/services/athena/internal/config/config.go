package config

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Logger   configs.LoggerConfig   `envconfig:"logger"`
	Postgres configs.PostgresConfig `envconfig:"postgres"`
	Pipeline PipelineConfig         `envconfig:"pipeline"`
}

type PipelineConfig struct {
	BufferSize     int           `envconfig:"buffer_size"      default:"1000"`
	FlushInterval  time.Duration `envconfig:"flush_interval"   default:"5s"`
	FlushBatchSize int           `envconfig:"flush_batch_size" default:"100"`
}

func NewConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}
	return cfg, nil
}
