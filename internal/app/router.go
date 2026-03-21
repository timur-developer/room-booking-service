package app

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"test-backend-1-timur-developer/internal/handler"
)

func NewRouter(logger *slog.Logger) http.Handler {
	router := chi.NewRouter()

	router.Use(chimiddleware.RequestID)
	router.Use(AccessLog(logger))
	router.Use(chimiddleware.Recoverer)

	router.Get("/_info", handler.Info(logger))

	return router
}
