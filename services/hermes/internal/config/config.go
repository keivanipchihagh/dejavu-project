package config

import "time"

type Config struct {
	Symbols []string `yaml:"symbols"`

	// Websocket batching configuration
	Websocket Websocket `yaml:"websocket"`
}

type Websocket struct {
	Queue WebsocketQueue `yaml:"queue"`
}

type WebsocketQueue struct {
	MaxSize       int           `yaml:"max_size"`       // Maximum items in queue before flushing
	FlushInterval time.Duration `yaml:"flush_interval"` // How often to flush the queue
}
