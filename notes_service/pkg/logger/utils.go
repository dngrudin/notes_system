package logger

import (
	"log/slog"

	"github.com/google/uuid"
)

func Err(err error) slog.Attr {
	return slog.Attr{Key: "error", Value: slog.StringValue(err.Error())}
}

func UUID(key string, id uuid.UUID) slog.Attr {
	return slog.Attr{Key: key, Value: slog.StringValue(id.String())}
}
