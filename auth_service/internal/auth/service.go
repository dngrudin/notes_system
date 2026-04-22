package auth

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dngrudin/notes_system/auth_service/pkg/jwt"
	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
	"github.com/dngrudin/notes_system/auth_service/pkg/password"
	"github.com/google/uuid"
)

type ServiceParams struct {
	JwtSecret        string
	JWTAccessExpiry  time.Duration
	JWTRefreshExpiry time.Duration
}

type Service interface {
	Register(ctx context.Context, userAuthParams UserAuthParams) (*User, error)
	Login(ctx context.Context, userAuthParams UserAuthParams) (*TokenPair, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error)
	Logout(ctx context.Context, userID uuid.UUID) error
	GetUser(ctx context.Context, userID uuid.UUID) (*User, error)

	GetJWTManager() *jwt.JWTManager
}

type service struct {
	repository      Repository
	jwtManager      *jwt.JWTManager
	refreshTokenExp time.Duration
}

func NewService(repository Repository, params ServiceParams) Service {
	return &service{repository: repository, jwtManager: jwt.NewJWTManager(params.JwtSecret, params.JWTAccessExpiry), refreshTokenExp: params.JWTRefreshExpiry}
}

func (s *service) GetJWTManager() *jwt.JWTManager {
	return s.jwtManager
}

func (s *service) Register(ctx context.Context, userAuthParams UserAuthParams) (*User, error) {
	log := slog.Default().With(slog.String("service", "Register"))

	if exist, err := s.repository.UserExist(ctx, userAuthParams.Email); err != nil {
		return nil, InternalError(err, "Error checking user exist")
	} else if exist {
		return nil, ErrUserAlreadyExists
	}

	hashedPassword, err := password.Hash(userAuthParams.Password)
	if err != nil {
		log.Error("Error generating hashed password", logger.Err(err))
		return nil, InternalError(err, "Error generating hashed password")
	}

	user := &User{
		ID:           uuid.New(),
		Email:        userAuthParams.Email,
		PasswordHash: hashedPassword,
		CreatedAt:    time.Now(),
	}

	if err := s.repository.CreateUser(ctx, user); err != nil {
		return nil, InternalError(err, "Error creating user")
	}

	return user, nil
}

func (s *service) Login(ctx context.Context, userAuthParams UserAuthParams) (*TokenPair, error) {
	log := slog.Default().With(slog.String("service", "Login"))

	user, err := s.repository.GetUserByEmail(ctx, userAuthParams.Email)
	if err != nil {
		return nil, InternalError(err, "Error getting user")
	}

	if user == nil || !password.Check(userAuthParams.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Email)
	if err != nil {
		log.Error("Error generating token", logger.Err(err))
		return nil, InternalError(err, "Error generating token")
	}

	refreshToken := uuid.New().String()

	refreshTokenEntity := &RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.refreshTokenExp),
		CreatedAt: time.Now(),
	}

	err = s.repository.CreateRefreshToken(ctx, refreshTokenEntity)
	if err != nil {
		return nil, InternalError(err, "Error creation refresh token")
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *service) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	log := slog.Default().With(slog.String("service", "RefreshToken"))

	token, err := s.repository.FindRefreshTokenByToken(ctx, refreshToken)
	if err != nil {
		return nil, InternalError(err, "Error getting refresh token")
	}

	if token == nil {
		log.Error(fmt.Sprintf("Refresh token '%s' not found", refreshToken))
		return nil, ErrRefreshTokenNotFound
	}

	if time.Now().After(token.ExpiresAt) {
		s.repository.DeleteRefreshToken(ctx, token.ID)
		return nil, ErrRefreshTokenHasExpired
	}

	user, err := s.repository.GetUserById(ctx, token.UserID)
	if err != nil {
		log.Error("Error getting user by id", logger.Err(err))
		return nil, InternalError(err, "Error getting user by id")
	}

	accessToken, err := s.jwtManager.GenerateToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	newRefreshToken := uuid.New().String()
	newRefreshTokenEntity := &RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		Token:     newRefreshToken,
		ExpiresAt: time.Now().Add(s.refreshTokenExp),
		CreatedAt: time.Now(),
	}

	err = s.repository.CreateRefreshToken(ctx, newRefreshTokenEntity)
	if err != nil {
		return nil, err
	}

	s.repository.DeleteRefreshToken(ctx, token.ID)

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *service) Logout(ctx context.Context, userID uuid.UUID) error {
	return s.repository.DeleteRefreshTokenByUserID(ctx, userID)
}

func (s *service) GetUser(ctx context.Context, userID uuid.UUID) (*User, error) {
	return s.repository.GetUserById(ctx, userID)
}
