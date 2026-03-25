package handler

import (
	"log/slog"
	"net/http"

	"test-backend-1-timur-developer/internal/httpx"
)

type infoResponse struct {
	Status string `json:"status"`
}

// Info godoc
//
// @Summary Информация о сервисе
// @Description Технический health endpoint, задокументированный как GET по контракту. Но согласно ТЗ работает исправно со всеми HTTP методами.
// @Tags Info
// @Produce json
// @Success 200 {object} SwaggerInfoResponse
// @Router /_info [get]
func Info(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := httpx.WriteJSON(w, http.StatusOK, infoResponse{Status: "ok"}); err != nil {
			logger.Error("encode info response", slog.Any("error", err))
		}
	}
}
