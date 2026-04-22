package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/dngrudin/notes_system/auth_service/pkg/apperror"
	"github.com/go-chi/render"
	"github.com/google/uuid"
)

type ErrorResponseDto struct {
	StatusCode int    `json:"-"`
	Error      string `json:"error"`
	Message    string `json:"message,omitempty"`
}

func NewErrorResponse(statusCode int, message string) *ErrorResponseDto {
	return &ErrorResponseDto{
		StatusCode: statusCode,
		Error:      http.StatusText(statusCode),
		Message:    message,
	}
}

func WrapErrorResponse(err error) *ErrorResponseDto {
	status := http.StatusInternalServerError

	var appError *apperror.Error
	if errors.As(err, &appError) {
		switch appError.Code() {
		case ErrorCodeInternal:
			status = http.StatusInternalServerError
		case ErrorCodeNotFound:
			status = http.StatusNotFound
		case ErrorCodeAlreadyExists:
			status = http.StatusConflict
		case ErrorCodeInvalidArgument:
			status = http.StatusBadRequest
		case ErrorCodeInvalidCredentials:
			status = http.StatusUnauthorized
		}
	}

	return NewErrorResponse(status, err.Error())
}

func (e *ErrorResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.StatusCode)
	return nil
}

type LoginRequestDto struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func (lr *LoginRequestDto) Bind(r *http.Request) error {
	return nil
}

type LogoutRequestDto struct {
	UserID string `json:"user_id" validate:"required,uuid"`
}

func (lr *LogoutRequestDto) Bind(r *http.Request) error {
	return nil
}

type LoginResponseDto struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (lr *LoginResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type RegisterRequestDto struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func (rr *RegisterRequestDto) Bind(r *http.Request) error {
	return nil
}

type RegisterResponseDto struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func (rr *RegisterResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type RefreshRequestDto struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

func (lr *RefreshRequestDto) Bind(r *http.Request) error {
	return nil
}

type RefreshResponseDto struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (lr *RefreshResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type GetUserProfileResponseDto struct {
	UserEmail string `json:"email"`
}

func (lr *GetUserProfileResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}
