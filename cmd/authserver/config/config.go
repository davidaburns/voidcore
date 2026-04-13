package config

import "github.com/BurntSushi/toml"

type Config struct {
	Logging  LoggingConfig
	Host     HostConfig
	Database DatabaseConfig
}

type LoggingConfig struct {
	Level string
}

type HostConfig struct {
	Host string
	Port int16
}

type DatabaseConfig struct {
	Server string
}

func LoadConfig(path string) (*Config, error) {
	var config Config
	if _, err := toml.DecodeFile(path, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
