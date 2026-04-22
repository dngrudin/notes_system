package server

import (
	"github.com/dngrudin/notes_system/notes_service/pkg/middleware/logger"
	"github.com/rs/cors"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

func NewRouter() *chi.Mux {
	r := chi.NewRouter()

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		Debug:            true,
	})

	r.Use(c.Handler)

	r.Use(UserIDMiddleware)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(logger.New())
	r.Use(middleware.Recoverer)
	r.Use(middleware.URLFormat)
	r.Use(render.SetContentType(render.ContentTypeJSON))

	return r
}
