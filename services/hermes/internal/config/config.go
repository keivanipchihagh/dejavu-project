package config

type Config struct {
	brokerConfig brokerConfig `yaml:"broker_config"`
}

type brokerConfig struct {
	Name         string   `yaml:"name"`
	Symbols      []string `yaml:"symbols"`
	Interval     []string `yaml:"interval"`
	WebsocketUrl string   `yaml:"websocket_url"`
}
