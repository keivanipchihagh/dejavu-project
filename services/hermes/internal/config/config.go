package config

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Symbols   []string               `envconfig:"symbols"`
	Websocket WebsocketConfig        `envconfig:"websocket"`
	Postgres  configs.PostgresConfig `envconfig:"postgres"`
	Logger    configs.LoggerConfig   `envconfig:"logger"`
}

// WebsocketConfig represents the configuration for the WebSocket connection.
type WebsocketConfig struct {
	// QueueMaxSize is the maximum size of the candlestick queue.
	// When the queue reaches this size, it will be automatically flushed.
	QueueMaxSize int `envconfig:"queue_max_size"`

	// QueueFlushInterval is the time interval between automatic flushes of the candlestick queue.
	QueueFlushInterval time.Duration `envconfig:"queue_flush_interval"`
}

func NewConfig() (Config, error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Error("could not find .env file")
	}

	// Parse environment variables into the service config struct
	var config Config
	if err := envconfig.Process("", &config); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	return config, nil
}
