package config

import (
	"log/slog"
	"time"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Config struct {
	ProjectID        string        `env:"PROJECT_ID,required"`
	ServiceAddress   string        `env:"SERVICE_ADDRESS,required"`
	HTTPReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"5s"`
	HTTPWriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"10s"`
	HTTPIdleTimeout  time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"120s"`
	Environment      string        `env:"ENVIRONMENT" envDefault:"LOCAL"`
	Debug            bool          `env:"DEBUG" envDefault:"false"`
}

func load(configs ...string) (*Config, error) {
	var err error
	if len(configs) > 0 {
		err = godotenv.Load(configs...)
	} else {
		err = godotenv.Load(".env")
	}
	if err != nil {
		slog.Info("can't find .env file. relying on env variables")
	} else {
		slog.Info("loaded .env file")
	}
	var config Config
	if err := env.Parse(&config); err != nil {
		slog.Error("failed to parse config", "err", err)
		return nil, err
	}
	return &config, nil
}

func MustLoad(configs ...string) *Config {
	cfg, err := load(configs...)
	if err != nil {
		panic(err)
	}
	return cfg
}
