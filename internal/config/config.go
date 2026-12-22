package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Port              string        `envconfig:"PORT" required:"true"`
	DBPath            string        `envconfig:"DB_PATH" required:"true"`
	NextTakingsWindow time.Duration `envconfig:"NEXT_TAKINGS_WINDOW" required:"true"`
}

func Load() (*Config, error) {
	const op = "config.Load"

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &cfg, nil
}
