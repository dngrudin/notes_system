package provider

import (
	"context"

	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/internal/notes"
	"github.com/dngrudin/notes_system/notes_service/internal/server"
	"github.com/dngrudin/notes_system/notes_service/pkg/database/mongodb"
	"github.com/go-chi/chi/v5"
)

type ServiceProvider struct {
	Server      *server.Server
	Router      *chi.Mux
	MongoDB     *mongodb.MongoDB
	NoteHandler notes.Handler
}

func New(ctx context.Context, config *config.Config) (*ServiceProvider, error) {
	sp := &ServiceProvider{}
	if err := sp.prepare(ctx, config, buildHttp, buildStorage, buildHandler); err != nil {
		return nil, err
	}

	return sp, nil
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
