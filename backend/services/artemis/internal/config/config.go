package config

import (
	"github.com/dejavu-project/pkg/configs"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	GrpcServer configs.GrpcServerConfig `envconfig:"grpc_server"`
	HttpServer configs.HttpServerConfig `envconfig:"http_server"`
	Logger     configs.LoggerConfig     `envconfig:"logger"`
	Postgres   configs.PostgresConfig   `envconfig:"postgres"`
	Jwt        configs.JwtConfig        `envconfig:"jwt"`
	Redis      configs.RedisConfig      `envconfig:"redis"`
	App        configs.AppConfig        `envconfig:"app"`
}

func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("", &config); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	return config, nil
}
