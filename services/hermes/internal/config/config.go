package config

import "time"

type Config struct {
	Symbols   []string        `envconfig:"symbols"`
	Websocket WebsocketConfig `envconfig:"websocket"`
}

type WebsocketConfig struct {
	QueueMaxSize       int           `envconfig:"queue_max_size"`
	QueueFlushInterval time.Duration `envconfig:"queue_flush_interval"`
}
