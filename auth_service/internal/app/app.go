package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/dngrudin/notes_system/auth_service/internal/app/provider"
	"github.com/dngrudin/notes_system/auth_service/internal/config"
	"github.com/dngrudin/notes_system/auth_service/internal/migration"
	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
)

func Run(ctx context.Context, config *config.Config) {
	sp, err := provider.New(ctx, config)
	if err != nil {
		slog.Error("Failed to init service", logger.Err(err))
		os.Exit(1)
	}
	defer sp.Close()

	err = migrate(sp, config)
	if err != nil {
		slog.Error("Failed to migrate storage", logger.Err(err))
		os.Exit(1)
	}

	sp.Server.Start(ctx)
}

func migrate(sp *provider.ServiceProvider, config *config.Config) error {
	migration := migration.New(migration.Params{
		TableName: config.Migration.TableName,
		Directory: config.Migration.Directory})

	sqlDB := sp.Postgres.GetDB()
	defer sqlDB.Close()

	return migration.Migrate(sqlDB)
}
