package auth

import "github.com/dngrudin/notes_system/auth_service/pkg/apperror"

const (
	ErrorCodeInternal apperror.ErrorCode = iota
	ErrorCodeNotFound
	ErrorCodeAlreadyExists
	ErrorCodeInvalidArgument
	ErrorCodeInvalidCredentials
)

var (
	ErrUserNotFound           = apperror.NewErrorf(ErrorCodeNotFound, "User not found")
	ErrUserAlreadyExists      = apperror.NewErrorf(ErrorCodeAlreadyExists, "User already exists")
	ErrInvalidCredentials     = apperror.NewErrorf(ErrorCodeInvalidCredentials, "Invalid credentials")
	ErrRefreshTokenNotFound   = apperror.NewErrorf(ErrorCodeInvalidCredentials, "Refresh token not found")
	ErrRefreshTokenHasExpired = apperror.NewErrorf(ErrorCodeInvalidCredentials, "Refresh token token has expired")
)

func InternalError(orig error, format string, a ...any) error {
	return apperror.WrapErrorf(orig, ErrorCodeInternal, format, a...)
}

func InvalidArgumentError(format string, a ...any) error {
	return apperror.NewErrorf(ErrorCodeInvalidArgument, format, a...)
}
