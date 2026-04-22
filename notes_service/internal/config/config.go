package config

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server  ServerConfig  `yaml:"http_server"`
	Storage StorageConfig `yaml:"storage"`
}

type ServerConfig struct {
	Host            string        `yaml:"host" env:"SERVER_HOST" env-default:"0.0.0.0"`
	Port            string        `yaml:"port" env:"SERVER_PORT" env-default:"8080"`
	Timeout         time.Duration `yaml:"timeout" env-default:"5s"`
	IdleTimeout     time.Duration `yaml:"idle_timeout" env-default:"60s"`
	ShutdownTimeout time.Duration `yaml:"shutdown_timeout" env-default:"10s"`
}

type StorageConfig struct {
	Host     string `yaml:"host" env:"STORAGE_HOST" env-default:"127.0.0.1"`
	Port     string `yaml:"port" env:"STORAGE_PORT" env-default:"27017"`
	User     string `yaml:"user" env:"STORAGE_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"STORAGE_USER_PWD"`
	DBName   string `yaml:"db_name" env:"STORAGE_DB_NAME" env-default:"notes"`
}

func MustLoad(configPath string) *Config {
	var cfg Config

	if _, err := os.Stat(configPath); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Fatalf("Error opening config file: %s", err)
		}

		err = cleanenv.ReadEnv(&cfg)
		if err != nil {
			log.Fatalf("Error reading environment variable: %s", err)
		}
	} else {
		err = cleanenv.ReadConfig(configPath, &cfg)
		if err != nil {
			log.Fatalf("Error reading config file: %s", err)
		}
	}
	return &cfg
}
