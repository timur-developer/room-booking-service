package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/httpx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"
)

type createRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type roomResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
}

type createRoomResponse struct {
	Room roomResponse `json:"room"`
}

type listRoomsResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

// CreateRoom godoc
//
// @Summary Создать переговорку
// @Description Создаёт переговорку. Доступно только для роли admin.
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerCreateRoomRequest true "Тело запроса создания переговорки"
// @Success 201 {object} SwaggerCreateRoomResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /rooms/create [post]
func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	var request createRoomRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if strings.TrimSpace(request.Name) == "" {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	room, err := h.roomUsecase.CreateRoom(r.Context(), subject.Role, request.Name, request.Description, request.Capacity)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		}

		h.logger.Error("create room failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusCreated, createRoomResponse{Room: mapRoom(room)}); err != nil {
		h.logger.Error("encode create room response", slog.Any("error", err))
	}
}

// ListRooms godoc
//
// @Summary Список переговорок
// @Description Возвращает список переговорок для ролей admin и user.
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SwaggerListRoomsResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /rooms/list [get]
func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	rooms, err := h.roomUsecase.ListRooms(r.Context())
	if err != nil {
		h.logger.Error("list rooms failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	responseRooms := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		responseRooms = append(responseRooms, mapRoom(room))
	}

	if err := httpx.WriteJSON(w, http.StatusOK, listRoomsResponse{Rooms: responseRooms}); err != nil {
		h.logger.Error("encode list rooms response", slog.Any("error", err))
	}
}

func mapRoom(room model.Room) roomResponse {
	createdAt := room.CreatedAt.UTC().Format(time.RFC3339)

	return roomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   &createdAt,
	}
}
