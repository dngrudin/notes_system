package config

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server    ServerConfig    `yaml:"http_server"`
	Storage   StorageConfig   `yaml:"storage"`
	Migration MigrationConfig `yaml:"migration"`
	JWT       JWTConfig       `yaml:"jwt"`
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
	Port     string `yaml:"port" env:"STORAGE_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"STORAGE_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"STORAGE_USER_PWD"`
	DBName   string `yaml:"db_name" env:"STORAGE_DB_NAME" env-default:"postgres"`
	SSLMode  string `yaml:"ssl_mode" env-default:"disable"`

	MaxConns        int32         `yaml:"max_conn" env-default:"10"`
	MinConns        int32         `yaml:"min_conn" env-default:"2"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" env-default:"1h"`
	MaxConnIdleTime time.Duration `yaml:"max_conn_idle_time" env-default:"30m"`
}

type MigrationConfig struct {
	TableName string `yaml:"table_name" env-default:"goose_migrations"`
	Directory string `yaml:"directory" env-default:"./migrations"`
}

type JWTConfig struct {
	JWTSecret        string        `yaml:"jwt_secret" env:"JWT_SECRET" env-required:"true"`
	JWTAccessExpiry  time.Duration `yaml:"jwt_access_expiry" env:"JWT_ACCESS_EXPIRY" env-default:"15m"`
	JWTRefreshExpiry time.Duration `yaml:"jwt_refresh_expiry" env:"JWT_REFRESH_EXPIRY" env-default:"168h"`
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
