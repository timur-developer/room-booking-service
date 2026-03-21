package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type infoResponse struct {
	Status string `json:"status"`
}

func Info(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		if err := json.NewEncoder(w).Encode(infoResponse{Status: "ok"}); err != nil {
			logger.Error("encode info response", slog.Any("error", err))
		}
	}
}
