package provider

import (
	"context"

	"github.com/dngrudin/notes_system/auth_service/internal/auth"
	"github.com/dngrudin/notes_system/auth_service/internal/config"
)

func buildHandler(ctx context.Context, sp *ServiceProvider, config *config.Config) error {
	repository := auth.NewRepository(sp.Postgres)
	service := auth.NewService(repository, auth.ServiceParams{JwtSecret: config.JWT.JWTSecret, JWTAccessExpiry: config.JWT.JWTAccessExpiry, JWTRefreshExpiry: config.JWT.JWTRefreshExpiry})
	sp.AuthHandler = auth.NewHandler(service)
	sp.AuthHandler.Register(sp.Router)

	return nil
}
