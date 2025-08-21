package config

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Server Server `envconfig:"server"`
}

type Server struct {
	Host string `envconfig:"host"`
	Port int    `envconfig:"port"`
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
