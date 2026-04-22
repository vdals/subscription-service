package config

import (
	"errors"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	App AppConfig `yaml:"app"`
	DB  DBConfig  `yaml:"db"`
	Log LogConfig `yaml:"log"`
}

type AppConfig struct {
	Port string `env:"APP_PORT" env-default:"8080" yaml:"port"`
}

type DBConfig struct {
	URL string `env:"DATABASE_URL" env-required:"true" yaml:"url"`
}

type LogConfig struct {
	Level string `env:"LOG_LEVEL" env-default:"info" yaml:"level"`
}

func Load() (*Config, error) {
	var cfg Config

	err := godotenv.Load()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
