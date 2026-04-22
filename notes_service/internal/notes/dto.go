package notes

import (
	"errors"
	"net/http"

	"github.com/dngrudin/notes_system/notes_service/pkg/apperror"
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
		}
	}

	return NewErrorResponse(status, err.Error())
}

func (e *ErrorResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	render.Status(r, e.StatusCode)
	return nil
}

type CreateNoteRequestDto struct {
	ID    string `json:"id" validate:"required,uuid"`
	Title string `json:"title" validate:"required"`
	Text  string `json:"text"`
}

func (cr *CreateNoteRequestDto) Bind(r *http.Request) error {
	return nil
}

type NoteResponseDto struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
	Text  string    `json:"text"`
}

func (nr NoteResponseDto) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type UpdateNoteRequestDto struct {
	Title string `json:"title" validate:"required"`
	Text  string `json:"text" validate:"required"`
}

func (cr *UpdateNoteRequestDto) Bind(r *http.Request) error {
	return nil
}
