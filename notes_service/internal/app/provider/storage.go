package provider

import (
	"context"

	"github.com/dngrudin/notes_system/notes_service/internal/config"
	"github.com/dngrudin/notes_system/notes_service/pkg/database/mongodb"
)

func buildStorage(ctx context.Context, sp *ServiceProvider, config *config.Config) (err error) {
	sp.MongoDB, err = mongodb.New(ctx, mongodb.Params{
		Host:     config.Storage.Host,
		Port:     config.Storage.Port,
		User:     config.Storage.User,
		Password: config.Storage.Password,
		DBName:   config.Storage.DBName,
	})

	return err
}
