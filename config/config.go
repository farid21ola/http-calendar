package config

import (
	"fmt"
	"http-calendar/pkg/logger"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Config struct {
	LoggerConfig logger.Config
	Port         string `env:"PORT" envDefault:"8080"`
}

func NewConfig() (*Config, error) {
	_ = godotenv.Load(".env")

	cfg := Config{}

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return &cfg, nil
}
