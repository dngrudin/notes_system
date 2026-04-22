package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dngrudin/notes_system/notes_service/pkg/logger"
)

type ServerParams struct {
	Host            string
	Port            string
	Timeout         time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type Server struct {
	params  ServerParams
	handler http.Handler
}

func New(params ServerParams, handler http.Handler) *Server {
	return &Server{params: params, handler: handler}
}

func (s *Server) Start(ctx context.Context) {
	done := make(chan struct{})
	sigTerm := make(chan os.Signal, 1)
	signal.Notify(sigTerm, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", s.params.Host, s.params.Port),
		Handler:      s.handler,
		ReadTimeout:  s.params.Timeout,
		WriteTimeout: s.params.Timeout,
		IdleTimeout:  s.params.IdleTimeout,
	}

	go func() {
		defer close(done)

		<-sigTerm
		slog.Info("Stopping server")

		ctx, cancel := context.WithTimeout(ctx, s.params.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("Failed to stop server", logger.Err(err))
		}
	}()

	slog.Info("Starting server", slog.String("address", fmt.Sprintf("%s:%s", s.params.Host, s.params.Port)))

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		signal.Stop(sigTerm)
		slog.Error("Failed to start server", logger.Err(err))
		return
	}

	<-done

	slog.Info("Server stopped")
}
