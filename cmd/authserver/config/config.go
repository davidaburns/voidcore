package config

import (
	"time"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Logging  LoggingConfig
	Host     HostConfig
	Database DatabaseConfig
	Auth     AuthConfig
}

type LoggingConfig struct {
	Level string `toml:"level"`
}

type HostConfig struct {
	Host string `toml:"host"`
	Port int16 `toml:"port"`
}

type DatabaseConfig struct {
	Server string `toml:"server"`
}

type AuthConfig struct{
	RealmsUpdateDelay time.Duration `toml:"realms_update_delay"`
}

func LoadConfig(path string) (*Config, error) {
	var config Config
	if _, err := toml.DecodeFile(path, &config); err != nil {
		return nil, err
	}

	return &config, nil
}
