package auth

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/dngrudin/notes_system/auth_service/pkg/jwt"
	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
	"github.com/go-chi/render"
)

type contextKey string

const (
	UserIDKey contextKey = "user_id"
	EmailKey  contextKey = "email"
)

func AuthMiddleware(jwtManager *jwt.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log := slog.Default().With(slog.String("middleware", "AuthMiddleware"))

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				log.Error("Authorization header required")
				render.Render(w, r, NewErrorResponse(http.StatusUnauthorized, "Authorization header required"))
				return
			}

			tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
			if tokenString == "" {
				log.Error("Bearer token required")
				render.Render(w, r, NewErrorResponse(http.StatusUnauthorized, "Bearer token required"))
				return
			}

			claims, err := jwtManager.VerifyToken(tokenString)
			if err != nil {
				log.Error("Token is not verified", logger.Err(err))
				render.Render(w, r, NewErrorResponse(http.StatusUnauthorized, "Token is not verified"))
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, EmailKey, claims.Email)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
