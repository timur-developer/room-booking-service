package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var timeOfDayPattern = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

type RoomHandler struct {
	roomUsecase usecase.RoomUsecase
	logger      *slog.Logger
}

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

type createScheduleRequest struct {
	ID         *string `json:"id,omitempty"`
	RoomID     string  `json:"roomId"`
	DaysOfWeek []int   `json:"daysOfWeek"`
	StartTime  string  `json:"startTime"`
	EndTime    string  `json:"endTime"`
}

type scheduleResponse struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type createScheduleResponse struct {
	Schedule scheduleResponse `json:"schedule"`
}

type listRoomsResponse struct {
	Rooms []roomResponse `json:"rooms"`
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
}

func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	var request createRoomRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if strings.TrimSpace(request.Name) == "" {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	room, err := h.roomUsecase.CreateRoom(r.Context(), subject.Role, request.Name, request.Description, request.Capacity)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			_ = writeError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		}

		h.logger.Error("create room failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := writeJSON(w, http.StatusCreated, createRoomResponse{Room: mapRoom(room)}); err != nil {
		h.logger.Error("encode create room response", slog.Any("error", err))
	}
}

func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	rooms, err := h.roomUsecase.ListRooms(r.Context())
	if err != nil {
		h.logger.Error("list rooms failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	responseRooms := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		responseRooms = append(responseRooms, mapRoom(room))
	}

	if err := writeJSON(w, http.StatusOK, listRoomsResponse{Rooms: responseRooms}); err != nil {
		h.logger.Error("encode list rooms response", slog.Any("error", err))
	}
}

func (h *RoomHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	roomID := chi.URLParam(r, "roomId")
	if _, err := uuid.Parse(roomID); err != nil {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	var request createScheduleRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if request.RoomID == "" || len(request.DaysOfWeek) == 0 || request.StartTime == "" || request.EndTime == "" {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if _, err := uuid.Parse(request.RoomID); err != nil {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if request.ID != nil {
		if _, err := uuid.Parse(strings.TrimSpace(*request.ID)); err != nil {
			_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		}
	}

	if roomID != request.RoomID {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if !timeOfDayPattern.MatchString(request.StartTime) || !timeOfDayPattern.MatchString(request.EndTime) {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	schedule, err := h.roomUsecase.CreateSchedule(
		r.Context(),
		subject.Role,
		roomID,
		request.DaysOfWeek,
		request.StartTime,
		request.EndTime,
	)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrForbidden):
			_ = writeError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		case errors.Is(err, usecase.ErrInvalidSchedule):
			_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		case errors.Is(err, model.ErrRoomNotFound):
			_ = writeError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		case errors.Is(err, model.ErrScheduleExists):
			_ = writeError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
			return
		}

		h.logger.Error("create schedule failed", slog.Any("error", err), slog.String("room_id", roomID), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := writeJSON(w, http.StatusCreated, createScheduleResponse{Schedule: mapSchedule(schedule)}); err != nil {
		h.logger.Error("encode create schedule response", slog.Any("error", err))
	}
}

func mapRoom(room model.Room) roomResponse {
	createdAt := room.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")

	return roomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   &createdAt,
	}
}

func mapSchedule(schedule model.Schedule) scheduleResponse {
	daysOfWeek := make([]int, len(schedule.DaysOfWeek))
	copy(daysOfWeek, schedule.DaysOfWeek)

	return scheduleResponse{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: daysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
	}
}
