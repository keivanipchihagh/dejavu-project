package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/sirupsen/logrus"
)

type Configs[T any] struct {
	Config  `envconfig:",squash"`
	Service T `envconfig:"service,omitempty" json:"service,omitempty"`
}

// Load reads .env into the environment, then fills and returns a Config.
func NewConfig[T any]() (*Configs[T], error) {
	// Load variables from .env file into OS environment
	if err := godotenv.Load(); err != nil {
		logrus.Println("No .env file found")
	}

	// Parse environment variables into the Config struct
	var cfg Configs[T]
	if err := envconfig.Process("", &cfg); err != nil {
		logrus.Fatalf("Failed to parse environment variables: %v", err)
	}

	return &cfg, nil
}
