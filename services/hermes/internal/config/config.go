package config

import "time"

type Config struct {
	Symbols   []string        `envconfig:"symbols"`
	Websocket WebsocketConfig `envconfig:"websocket"`
}

// WebsocketConfig represents the configuration for the WebSocket connection.
type WebsocketConfig struct {
	// QueueMaxSize is the maximum size of the candlestick queue.
	// When the queue reaches this size, it will be automatically flushed.
	QueueMaxSize int `envconfig:"queue_max_size"`

	// QueueFlushInterval is the time interval between automatic flushes of the candlestick queue.
	QueueFlushInterval time.Duration `envconfig:"queue_flush_interval"`
}
