package main

import (
	"context"
	"flag"
	"log/slog"
	"os"

	"github.com/dngrudin/notes_system/notes_service/internal/app"
	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/pkg/logger"
)

const (
	version = "0.0.1"
)

var (
	configPath   *string
	prettyLogger *bool
)

func init() {
	configPath = flag.String("config", "./config.yaml", "path to config file")
	prettyLogger = flag.Bool("pretty_log", true, "using pretty logger")
}

func main() {
	flag.Parse()

	config := config.MustLoad(*configPath)

	setupLogger(*prettyLogger)

	slog.Info("Starting Authentication service", slog.String("version", version))

	ctx := context.Background()

	app.Run(ctx, config)
}

func setupLogger(isPrettyLogger bool) {
	var logHandler slog.Handler
	if isPrettyLogger {
		logHandler = logger.NewPrettyHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	} else {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}

	slog.SetDefault(slog.New(logHandler))
}
