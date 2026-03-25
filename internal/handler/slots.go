package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/httpx"
	"test-backend-1-timur-developer/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type slotResponse struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type listSlotsResponse struct {
	Slots []slotResponse `json:"slots"`
}

// ListAvailableSlots godoc
//
// @Summary Список доступных слотов
// @Description Возвращает доступные для бронирования слоты для выбранной переговорки и UTC-даты. Пустой список возвращается, если расписания нет или на эту дату нет доступных слотов.
// @Tags Slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param date query string true "Дата в UTC в формате YYYY-MM-DD"
// @Success 200 {object} SwaggerListSlotsResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 404 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *RoomHandler) ListAvailableSlots(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	roomID := chi.URLParam(r, "roomId")
	if _, err := uuid.Parse(roomID); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	dateValue := strings.TrimSpace(r.URL.Query().Get("date"))
	if dateValue == "" {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	slots, err := h.roomUsecase.ListAvailableSlots(r.Context(), roomID, date.UTC())
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			_ = httpx.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		}

		h.logger.Error("list available slots failed", slog.Any("error", err), slog.String("room_id", roomID), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	responseSlots := make([]slotResponse, 0, len(slots))
	for _, slot := range slots {
		responseSlots = append(responseSlots, mapSlot(slot))
	}

	if err := httpx.WriteJSON(w, http.StatusOK, listSlotsResponse{Slots: responseSlots}); err != nil {
		h.logger.Error("encode list available slots response", slog.Any("error", err))
	}
}

func mapSlot(slot model.Slot) slotResponse {
	return slotResponse{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.Start.UTC().Format(time.RFC3339),
		End:    slot.End.UTC().Format(time.RFC3339),
	}
}
