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
	"test-backend-1-timur-developer/internal/httpx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

var timeOfDayPattern = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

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

// CreateSchedule godoc
//
// @Summary Создать расписание переговорки
// @Description Создаёт неизменяемое расписание для переговорки. Поле schedule.id в исходном api.yaml указано, но никак не используется, поэтому оно опциональное и игнорируется при обработке запроса.
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param request body SwaggerCreateScheduleRequest true "Тело запроса создания расписания"
// @Success 201 {object} SwaggerCreateScheduleResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 404 {object} SwaggerErrorResponse
// @Failure 409 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *RoomHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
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

	var request createScheduleRequest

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

	if request.RoomID == "" || len(request.DaysOfWeek) == 0 || request.StartTime == "" || request.EndTime == "" {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if _, err := uuid.Parse(request.RoomID); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if request.ID != nil {
		if _, err := uuid.Parse(strings.TrimSpace(*request.ID)); err != nil {
			_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		}
	}

	if roomID != request.RoomID {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if !timeOfDayPattern.MatchString(request.StartTime) || !timeOfDayPattern.MatchString(request.EndTime) {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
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
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		case errors.Is(err, usecase.ErrInvalidSchedule):
			_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		case errors.Is(err, model.ErrRoomNotFound):
			_ = httpx.WriteError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
			return
		case errors.Is(err, model.ErrScheduleExists):
			_ = httpx.WriteError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
			return
		}

		h.logger.Error("create schedule failed", slog.Any("error", err), slog.String("room_id", roomID), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusCreated, createScheduleResponse{Schedule: mapSchedule(schedule)}); err != nil {
		h.logger.Error("encode create schedule response", slog.Any("error", err))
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
