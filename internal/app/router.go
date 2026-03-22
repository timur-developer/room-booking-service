package app

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func NewRouter(
	logger *slog.Logger,
	authMiddleware func(http.Handler) http.Handler,
	infoHandler http.Handler,
	registerPublicRoutes func(chi.Router),
	registerProtectedRoutes func(chi.Router),
) http.Handler {
	router := chi.NewRouter()

	router.Use(chimiddleware.RequestID)
	router.Use(AccessLog(logger))
	router.Use(chimiddleware.Recoverer)

	router.Method(http.MethodGet, "/_info", infoHandler)
	if registerPublicRoutes != nil {
		registerPublicRoutes(router)
	}

	if authMiddleware != nil {
		router.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			if registerProtectedRoutes != nil {
				registerProtectedRoutes(r)
			}
		})
	}

	return router
}
