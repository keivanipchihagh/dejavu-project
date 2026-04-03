package config

import (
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
