package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"test-backend-1-timur-developer/internal/config"
)

type App struct {
	logger *slog.Logger
	server *http.Server
	config config.Config
}

func New(cfg config.Config, logger *slog.Logger) *App {
	router := NewRouter(logger)

	return &App{
		logger: logger,
		server: NewServer(cfg, router),
		config: cfg,
	}
}

func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("starting http server", slog.String("addr", a.server.Addr))
		errCh <- a.server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		a.logger.Info("http server shutting down")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.config.ShutdownTimeout)
		defer cancel()

		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}

		err := <-errCh
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("server stopped with error: %w", err)
	}
}
