package provider

import (
	"context"

	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/internal/notes"
)

func buildHandler(ctx context.Context, sp *ServiceProvider, config *config.Config) error {
	repository := notes.NewRepository(sp.MongoDB)
	service := notes.NewService(repository)
	sp.NoteHandler = notes.NewHandler(service)
	sp.NoteHandler.Register(sp.Router)

	return nil
}
