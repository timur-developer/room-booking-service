package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"
)

type roomUsecase interface {
	CreateRoom(ctx context.Context, role, name string, description *string, capacity *int) (model.Room, error)
	ListRooms(ctx context.Context) ([]model.Room, error)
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

type listRoomsResponse struct {
	Rooms []roomResponse `json:"rooms"`
}

func CreateRoom(logger *slog.Logger, roomUsecase roomUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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

		room, err := roomUsecase.CreateRoom(r.Context(), subject.Role, request.Name, request.Description, request.Capacity)
		if err != nil {
			if errors.Is(err, usecase.ErrForbidden) {
				_ = writeError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
				return
			}

			logger.Error("create room failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
			_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
			return
		}

		if err := writeJSON(w, http.StatusCreated, createRoomResponse{Room: mapRoom(room)}); err != nil {
			logger.Error("encode create room response", slog.Any("error", err))
		}
	}
}

func ListRooms(logger *slog.Logger, roomUsecase roomUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		subject, ok := authctx.SubjectFromContext(r.Context())
		if !ok {
			_ = writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
			return
		}

		rooms, err := roomUsecase.ListRooms(r.Context())
		if err != nil {
			logger.Error("list rooms failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
			_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
			return
		}

		responseRooms := make([]roomResponse, 0, len(rooms))
		for _, room := range rooms {
			responseRooms = append(responseRooms, mapRoom(room))
		}

		if err := writeJSON(w, http.StatusOK, listRoomsResponse{Rooms: responseRooms}); err != nil {
			logger.Error("encode list rooms response", slog.Any("error", err))
		}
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
