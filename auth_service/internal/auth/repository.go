package auth

import (
	"errors"
	"log/slog"
	"time"

	"github.com/dngrudin/notes_system/auth_service/pkg/database/postgres"
	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"context"
)

type Repository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserById(ctx context.Context, id uuid.UUID) (*User, error)
	UserExist(ctx context.Context, email string) (bool, error)

	CreateRefreshToken(ctx context.Context, token *RefreshToken) error
	FindRefreshTokenByToken(ctx context.Context, tokenStr string) (*RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, id uuid.UUID) error
	DeleteRefreshTokenByUserID(ctx context.Context, userID uuid.UUID) error
}

type repository struct {
	db *postgres.Postgres
}

func NewRepository(db *postgres.Postgres) Repository {
	return &repository{db: db}
}

func (r *repository) CreateUser(ctx context.Context, user *User) error {
	log := slog.Default().With(slog.String("repository", "CreateUser"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, "INSERT INTO users(id, email, encrypted_pwd, created_at) VALUES ($1, $2, $3, $4)", user.ID.String(), user.Email, user.PasswordHash, user.CreatedAt)
	if err != nil {
		log.Error("Error creation user", logger.Err(err))
		return err
	}

	return nil
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	log := slog.Default().With(slog.String("repository", "GetUserByEmail"))

	var user User

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	err := r.db.Pool.QueryRow(ctx, "SELECT id, email, encrypted_pwd, created_at FROM users WHERE email=$1", email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		log.Error("Error find user", logger.Err(err))
		return nil, err
	}

	return &user, nil
}

func (r *repository) GetUserById(ctx context.Context, id uuid.UUID) (*User, error) {
	log := slog.Default().With(slog.String("repository", "GetUserById"))

	var user User

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	err := r.db.Pool.QueryRow(ctx, "SELECT id, email, encrypted_pwd, created_at FROM users WHERE id=$1", id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		log.Error("Error find user", logger.Err(err))
		return nil, err
	}

	return &user, nil
}

func (r *repository) UserExist(ctx context.Context, email string) (bool, error) {
	log := slog.Default().With(slog.String("repository", "UserExist"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	var i int32
	err := r.db.Pool.QueryRow(ctx, "SELECT 1 FROM users WHERE email=$1", email).
		Scan(&i)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}

		log.Error("Error checking user exist", logger.Err(err))
		return false, err
	}

	return true, nil
}

func (r *repository) CreateRefreshToken(ctx context.Context, token *RefreshToken) error {
	log := slog.Default().With(slog.String("repository", "CreateRefreshToken"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, "INSERT INTO refresh_tokens (id, user_id, token, expires_at, created_at) VALUES ($1, $2, $3, $4, $5)", token.ID,
		token.UserID,
		token.Token,
		token.ExpiresAt,
		token.CreatedAt)

	if err != nil {
		log.Error("Error creation refresh token", logger.Err(err))
		return err
	}

	return nil
}

func (r *repository) FindRefreshTokenByToken(ctx context.Context, tokenStr string) (*RefreshToken, error) {
	log := slog.Default().With(slog.String("repository", "FindRefreshTokenByToken"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	var token RefreshToken

	err := r.db.Pool.QueryRow(ctx, "SELECT id, user_id, token, expires_at, created_at FROM refresh_tokens WHERE token = $1", tokenStr).
		Scan(&token.ID, &token.UserID, &token.Token, &token.ExpiresAt, &token.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		log.Error("Error find refresh token", logger.Err(err))
		return nil, err
	}

	return &token, nil
}

func (r *repository) DeleteRefreshToken(ctx context.Context, id uuid.UUID) error {
	log := slog.Default().With(slog.String("repository", "DeleteRefreshToken"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, "DELETE FROM refresh_tokens WHERE id = $1", id)

	if err != nil {
		log.Error("Error deleting refresh token", logger.Err(err))
		return err
	}

	return nil
}

func (r *repository) DeleteRefreshTokenByUserID(ctx context.Context, userID uuid.UUID) error {
	log := slog.Default().With(slog.String("repository", "DeleteRefreshTokenByUserID"))

	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	_, err := r.db.Pool.Exec(ctx, "DELETE FROM refresh_tokens WHERE user_id = $1", userID)

	if err != nil {
		log.Error("Error deleting refresh token", logger.Err(err))
		return err
	}

	return nil
}
