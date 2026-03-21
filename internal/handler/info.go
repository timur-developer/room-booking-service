package handler

import (
	"log/slog"
	"net/http"
)

type infoResponse struct {
	Status string `json:"status"`
}

func Info(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := writeJSON(w, http.StatusOK, infoResponse{Status: "ok"}); err != nil {
			logger.Error("encode info response", slog.Any("error", err))
		}
	}
}
