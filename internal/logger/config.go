package logger

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type LoggerConfig struct {
	Level  string `envconfig:"LEVEL" required:"true"`
	Folder string `envconfig:"FOLDER" required:"true"`
}

func NewConfig() (LoggerConfig, error) {
	var cfg LoggerConfig
	if err := envconfig.Process("LOGGER", &cfg); err != nil {
		return LoggerConfig{}, fmt.Errorf("logger.NewConfig: %w", err)
	}
	return cfg, nil
}

func NewConfigMust() LoggerConfig {
	cfg, err := NewConfig()
	if err != nil {
		panic(err)
	}
	return cfg
}
