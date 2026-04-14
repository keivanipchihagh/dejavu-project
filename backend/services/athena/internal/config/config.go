package config

import (
	"time"

	"github.com/dejavu-project/pkg/configs"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	GrpcServer configs.GrpcServerConfig `envconfig:"grpc_server"`
	HttpServer configs.HttpServerConfig `envconfig:"http_server"`
	Logger     configs.LoggerConfig     `envconfig:"logger"`
	Postgres   configs.PostgresConfig   `envconfig:"postgres"`
	Jwt        configs.JwtConfig        `envconfig:"jwt"`
	Pipeline   PipelineConfig           `envconfig:"pipeline"`
	KuCoin     KuCoinConfig             `envconfig:"kucoin"`
	Nobitex    NobitexConfig            `envconfig:"nobitex"`
}

type PipelineConfig struct {
	BufferSize     int           `envconfig:"buffer_size"`
	FlushInterval  time.Duration `envconfig:"flush_interval"`
	FlushBatchSize int           `envconfig:"flush_batch_size"`
}

type KuCoinConfig struct {
	RestUrl string `envconfig:"rest_url"`
}

type NobitexConfig struct {
	ApiToken string `envconfig:"api_token"`
	WsUrl    string `envconfig:"ws_url"`
	RestUrl  string `envconfig:"rest_url"`
}

func NewConfig() (Config, error) {
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Error("could not find .env file")
	}

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}
	return cfg, nil
}
