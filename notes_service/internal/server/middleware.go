package server

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func UserIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userIDText := r.Header.Get("X-User-Id")

		if userIDText == "" {
			http.Error(w, "Missing X-User-Id header", http.StatusBadRequest)
			return
		}

		userID, err := uuid.Parse(userIDText)
		if err != nil {
			http.Error(w, "Invalid X-User-Id value", http.StatusBadRequest)
			return
		}

		ctx := context.WithValue(r.Context(), UserIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	return userID, ok
}
