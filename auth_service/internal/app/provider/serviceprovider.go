package provider

import (
	"context"

	"github.com/dngrudin/notes_system/auth_service/internal/auth"
	"github.com/dngrudin/notes_system/auth_service/internal/config"
	"github.com/dngrudin/notes_system/auth_service/internal/server"
	"github.com/dngrudin/notes_system/auth_service/pkg/database/postgres"
	"github.com/go-chi/chi/v5"
)

type ServiceProvider struct {
	Server      *server.Server
	Router      *chi.Mux
	Postgres    *postgres.Postgres
	AuthHandler auth.Handler
}

func New(ctx context.Context, config *config.Config) (*ServiceProvider, error) {
	sp := &ServiceProvider{}
	if err := sp.prepare(ctx, config, buildHttp, buildStorage, buildHandler); err != nil {
		return nil, err
	}

	return sp, nil
}

func (sp *ServiceProvider) Close() {
	if sp.Postgres != nil {
		sp.Postgres.Close()
	}
}

type builder func(context.Context, *ServiceProvider, *config.Config) error

func (sp *ServiceProvider) prepare(ctx context.Context, config *config.Config, builders ...builder) error {
	for _, b := range builders {
		if err := b(ctx, sp, config); err != nil {
			return err
		}
	}

	return nil
}
