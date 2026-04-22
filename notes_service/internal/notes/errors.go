package notes

import "github.com/dngrudin/notes_system/notes_service/pkg/apperror"

const (
	ErrorCodeInternal apperror.ErrorCode = iota
	ErrorCodeNotFound
	ErrorCodeAlreadyExists
	ErrorCodeInvalidArgument
)

var (
	ErrNoteNotFound      = apperror.NewErrorf(ErrorCodeNotFound, "Note not found")
	ErrNoteAlreadyExists = apperror.NewErrorf(ErrorCodeAlreadyExists, "Note already exists")
)

func InternalError(orig error, format string, a ...any) error {
	return apperror.WrapErrorf(orig, ErrorCodeInternal, format, a...)
}

func InvalidArgumentError(format string, a ...any) error {
	return apperror.NewErrorf(ErrorCodeInvalidArgument, format, a...)
}
