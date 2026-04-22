package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/dngrudin/notes_system/notes_service/internal/app/provider"
	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/pkg/logger"
)

func Run(ctx context.Context, config *config.Config) {
	sp, err := provider.New(ctx, config)
	if err != nil {
		slog.Error("Failed to init service", logger.Err(err))
		os.Exit(1)
	}

	sp.Server.Start(ctx)
}
