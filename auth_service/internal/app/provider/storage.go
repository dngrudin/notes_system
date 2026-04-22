package provider

import (
	"context"

	"github.com/dngrudin/notes_system/auth_service/internal/config"
	"github.com/dngrudin/notes_system/auth_service/pkg/database/postgres"
)

func buildStorage(ctx context.Context, sp *ServiceProvider, config *config.Config) (err error) {
	sp.Postgres, err = postgres.New(ctx, postgres.Params{
		Host:            config.Storage.Host,
		Port:            config.Storage.Port,
		User:            config.Storage.User,
		Password:        config.Storage.Password,
		DBName:          config.Storage.DBName,
		SSLMode:         config.Storage.SSLMode,
		MaxConns:        config.Storage.MaxConns,
		MinConns:        config.Storage.MinConns,
		MaxConnLifetime: config.Storage.MaxConnLifetime,
		MaxConnIdleTime: config.Storage.MaxConnIdleTime,
	})

	return
}
