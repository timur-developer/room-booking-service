package handler

import (
	"log/slog"
	"net/http"

	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
)

type RoomHandler struct {
	roomUsecase usecase.RoomUsecase
	logger      *slog.Logger
}

func NewRoomHandler(roomUsecase usecase.RoomUsecase, logger *slog.Logger) *RoomHandler {
	return &RoomHandler{
		roomUsecase: roomUsecase,
		logger:      logger,
	}
}

func (h *RoomHandler) RegisterProtected(r chi.Router) {
	r.Method(http.MethodPost, "/rooms/create", http.HandlerFunc(h.CreateRoom))
	r.Method(http.MethodGet, "/rooms/list", http.HandlerFunc(h.ListRooms))
	r.Method(http.MethodPost, "/rooms/{roomId}/schedule/create", http.HandlerFunc(h.CreateSchedule))
	r.Method(http.MethodGet, "/rooms/{roomId}/slots/list", http.HandlerFunc(h.ListAvailableSlots))
}
