package provider

import (
	"context"

	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/internal/server"
)

func buildHttp(ctx context.Context, sp *ServiceProvider, config *config.Config) error {
	sp.Router = server.NewRouter()
	sp.Server = server.New(server.ServerParams{Host: config.Server.Host, Port: config.Server.Port,
		Timeout:         config.Server.Timeout,
		IdleTimeout:     config.Server.IdleTimeout,
		ShutdownTimeout: config.Server.ShutdownTimeout}, sp.Router)

	return nil
}
