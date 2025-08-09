package config

import "time"

type Config struct {
	binance BinanceConfig `yaml:"binance"`
}

type BinanceConfig struct {
	Symbols          []string      `yaml:"symbols"`
	Intervals        []string      `yaml:"intervals"`
	Host             string        `yaml:"host"`
	Scheme           string        `yaml:"scheme"`
	HandshakeTimeout time.Duration `yaml:"handshake_timeout"`
}
