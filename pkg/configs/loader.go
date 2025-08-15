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

// NewConfigs loads both base configuration and service-specific configuration
// into a single struct.
func NewConfigs[T any]() (*Configs[T], error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		logrus.WithError(err).Error("could not find .env file")
	}

	// Parse environment variables into the Config struct
	var baseCfg Config
	if err := envconfig.Process("", &baseCfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	// Parse environment variables into the service config struct
	var serviceCfg T
	if err := envconfig.Process("", &serviceCfg); err != nil {
		logrus.WithError(err).Error("failed to parse environment variables")
	}

	return &Configs[T]{
		Config:  baseCfg,
		Service: serviceCfg,
	}, nil
}
