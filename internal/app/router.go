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
	dummyLoginHandler http.Handler,
	createRoomHandler http.Handler,
	listRoomsHandler http.Handler,
) http.Handler {
	router := chi.NewRouter()

	router.Use(chimiddleware.RequestID)
	router.Use(AccessLog(logger))
	router.Use(chimiddleware.Recoverer)

	router.Method(http.MethodGet, "/_info", infoHandler)
	router.Method(http.MethodPost, "/dummyLogin", dummyLoginHandler)

	if authMiddleware != nil {
		router.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Method(http.MethodPost, "/rooms/create", createRoomHandler)
			r.Method(http.MethodGet, "/rooms/list", listRoomsHandler)
		})
	}

	return router
}
