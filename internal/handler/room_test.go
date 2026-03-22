package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"
)

type stubRoomUsecase struct {
	createRoomResult model.Room
	createRoomErr    error
	listRoomsResult  []model.Room
	listRoomsErr     error
	role             string
	name             string
	description      *string
	capacity         *int
}

func (s *stubRoomUsecase) CreateRoom(_ context.Context, role, name string, description *string, capacity *int) (model.Room, error) {
	s.role = role
	s.name = name
	s.description = description
	s.capacity = capacity

	if s.createRoomErr != nil {
		return model.Room{}, s.createRoomErr
	}

	return s.createRoomResult, nil
}

func (s *stubRoomUsecase) ListRooms(_ context.Context) ([]model.Room, error) {
	if s.listRoomsErr != nil {
		return nil, s.listRoomsErr
	}

	return s.listRoomsResult, nil
}

func TestCreateRoomSuccess(t *testing.T) {
	t.Parallel()

	description := "Quiet room"
	capacity := 8
	roomUsecase := &stubRoomUsecase{
		createRoomResult: model.Room{
			ID:          "00000000-0000-0000-0000-000000000010",
			Name:        "Focus Room",
			Description: &description,
			Capacity:    &capacity,
			CreatedAt:   time.Date(2026, time.March, 21, 12, 0, 0, 0, time.UTC),
		},
	}
	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), roomUsecase)

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room","description":"Quiet room","capacity":8}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleAdmin),
	}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"room\":{\"id\":\"00000000-0000-0000-0000-000000000010\",\"name\":\"Focus Room\",\"description\":\"Quiet room\",\"capacity\":8,\"createdAt\":\"2026-03-21T12:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if roomUsecase.role != string(model.RoleAdmin) {
		t.Fatalf("unexpected role: %q", roomUsecase.role)
	}
}

func TestCreateRoomInvalidRequest(t *testing.T) {
	t.Parallel()

	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), &stubRoomUsecase{})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"   "}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), &stubRoomUsecase{})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCreateRoomUnknownField(t *testing.T) {
	t.Parallel()

	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), &stubRoomUsecase{})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room","extra":"x"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomMultipleJSONObjects(t *testing.T) {
	t.Parallel()

	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), &stubRoomUsecase{})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}{"name":"Another Room"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomForbidden(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{createRoomErr: usecase.ErrForbidden}
	handler := CreateRoom(slog.New(slog.NewJSONHandler(io.Discard, nil)), roomUsecase)
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestListRoomsSuccess(t *testing.T) {
	t.Parallel()

	description := "Quiet room"
	capacity := 8
	roomUsecase := &stubRoomUsecase{
		listRoomsResult: []model.Room{
			{
				ID:          "00000000-0000-0000-0000-000000000010",
				Name:        "Focus Room",
				Description: &description,
				Capacity:    &capacity,
				CreatedAt:   time.Date(2026, time.March, 21, 12, 0, 0, 0, time.UTC),
			},
		},
	}
	handler := ListRooms(slog.New(slog.NewJSONHandler(io.Discard, nil)), roomUsecase)
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"rooms\":[{\"id\":\"00000000-0000-0000-0000-000000000010\",\"name\":\"Focus Room\",\"description\":\"Quiet room\",\"capacity\":8,\"createdAt\":\"2026-03-21T12:00:00Z\"}]}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListRoomsUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	handler := ListRooms(slog.New(slog.NewJSONHandler(io.Discard, nil)), &stubRoomUsecase{})
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListRoomsInternalError(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{listRoomsErr: errors.New("boom")}
	handler := ListRooms(slog.New(slog.NewJSONHandler(io.Discard, nil)), roomUsecase)
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
