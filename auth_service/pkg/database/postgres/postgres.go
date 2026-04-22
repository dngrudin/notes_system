package postgres

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/dngrudin/notes_system/auth_service/pkg/logger"

	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

type Params struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string

	// Pool settings
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

type Postgres struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context, params Params) (*Postgres, error) {
	log := slog.Default().With(slog.String("postgres", "New"))

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		params.Host, params.Port, params.User, params.Password, params.DBName, params.SSLMode,
	)

	pgConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Error("PostgreSQL parse config error", logger.Err(err))
		return nil, fmt.Errorf("PostgreSQL config error: %w", err)
	}

	pgConfig.MaxConns = params.MaxConns
	pgConfig.MinConns = params.MinConns
	pgConfig.MaxConnLifetime = params.MaxConnLifetime
	pgConfig.MaxConnIdleTime = params.MaxConnIdleTime

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, pgConfig)
	if err != nil {
		log.Error("PostgreSQL pool creations error", logger.Err(err))
		return nil, fmt.Errorf("PostgreSQL pool creations error: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		log.Error("PostgreSQL ping error", logger.Err(err))
		return nil, fmt.Errorf("PostgreSQL ping error: %w", err)
	}

	return &Postgres{Pool: pool}, nil
}

func (p *Postgres) Close() {
	p.Pool.Close()
}

func (p *Postgres) GetDB() *sql.DB {
	return stdlib.OpenDBFromPool(p.Pool)
}
