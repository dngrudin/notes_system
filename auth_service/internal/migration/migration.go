package migration

import (
	"database/sql"
	"log/slog"

	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
	"github.com/pressly/goose"
)

type Params struct {
	TableName string
	Directory string
}

type Migration struct {
	params Params
}

func New(params Params) *Migration {
	return &Migration{params: params}
}

func (t *Migration) Migrate(sqlDB *sql.DB) error {
	log := slog.Default().With(slog.String("migration", "Migrate"))

	goose.SetTableName(t.params.TableName)

	if err := goose.Up(sqlDB, t.params.Directory); err != nil {
		log.Error("Failed to apply migrations: %s", logger.Err(err))
		return err
	}

	log.Info("All migrations applied successfully")
	return nil
}
