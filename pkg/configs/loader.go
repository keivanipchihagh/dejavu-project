package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

// Configs is a generic container for application configuration.
//
// It includes a base Config (embedded) and a generic service-specific configuration
// struct of type T.
type Configs[T any] struct {
	Config  `envconfig:",squash"`
	Service T `envconfig:"service"`
}

// NewConfig loads environment variables into a Configs struct.
//
// It first attempts to read a `.env` file using `godotenv`, then populates the
// fields of the Configs struct (including any service-specific fields)
// using `envconfig`.
func NewConfig[T any]() (*Configs[T], error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Error("could not find .env file")
	}

	// Parse environment variables into the Config struct
	var cfg Configs[T]
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	return &cfg, nil
}

// NewServiceConfig loads only service-specific configuration without the base config.
// This is useful when you only need service-specific settings.
func NewServiceConfig[T any]() (*T, error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Error("could not find .env file")
	}

	// Parse environment variables into the service config struct
	var cfg T
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	return &cfg, nil
}
