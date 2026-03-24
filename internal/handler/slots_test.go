package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/model"
)

func TestListAvailableSlotsSuccess(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{
		listSlotsResult: []model.Slot{
			{
				ID:     "00000000-0000-0000-0000-000000000030",
				RoomID: "00000000-0000-0000-0000-000000000010",
				Start:  time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
				End:    time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
			},
		},
	}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-23", nil)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	roomHandler.ListAvailableSlots(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"slots\":[{\"id\":\"00000000-0000-0000-0000-000000000030\",\"roomId\":\"00000000-0000-0000-0000-000000000010\",\"start\":\"2026-03-23T09:00:00Z\",\"end\":\"2026-03-23T09:30:00Z\"}]}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if roomUsecase.listSlotsRoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("unexpected room id: %q", roomUsecase.listSlotsRoomID)
	}

	if !roomUsecase.listSlotsDate.Equal(time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected date: %v", roomUsecase.listSlotsDate)
	}
}

func TestListAvailableSlotsUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-23", nil)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()

	roomHandler.ListAvailableSlots(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListAvailableSlotsInvalidRequest(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	testCases := []struct {
		name   string
		roomID string
		url    string
	}{
		{
			name:   "invalid_room_id",
			roomID: "invalid",
			url:    "/rooms/invalid/slots/list?date=2026-03-23",
		},
		{
			name:   "missing_date",
			roomID: "00000000-0000-0000-0000-000000000010",
			url:    "/rooms/00000000-0000-0000-0000-000000000010/slots/list",
		},
		{
			name:   "invalid_date_format",
			roomID: "00000000-0000-0000-0000-000000000010",
			url:    "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=23-03-2026",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			req = withRoomIDParam(req, tc.roomID)
			req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
			rec := httptest.NewRecorder()

			roomHandler.ListAvailableSlots(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}
		})
	}
}

func TestListAvailableSlotsNotFound(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{listSlotsErr: model.ErrRoomNotFound}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-23", nil)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	roomHandler.ListAvailableSlots(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"ROOM_NOT_FOUND\",\"message\":\"room not found\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListAvailableSlotsEmptyResponse(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-22", nil)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.ListAvailableSlots(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"slots\":[]}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListAvailableSlotsInternalError(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{listSlotsErr: errors.New("boom")}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/00000000-0000-0000-0000-000000000010/slots/list?date=2026-03-23", nil)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	roomHandler.ListAvailableSlots(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}
