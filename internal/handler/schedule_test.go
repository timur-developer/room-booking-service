package handler

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"
)

func TestCreateScheduleSuccess(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{
		createScheduleResult: model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1, 3, 5},
			StartTime:  "09:00",
			EndTime:    "10:30",
		},
	}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/00000000-0000-0000-0000-000000000010/schedule/create",
		strings.NewReader(`{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1,3,5],"startTime":"09:00","endTime":"10:30"}`),
	)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleAdmin),
	}))
	rec := httptest.NewRecorder()

	roomHandler.CreateSchedule(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"schedule\":{\"id\":\"00000000-0000-0000-0000-000000000020\",\"roomId\":\"00000000-0000-0000-0000-000000000010\",\"daysOfWeek\":[1,3,5],\"startTime\":\"09:00\",\"endTime\":\"10:30\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if roomUsecase.scheduleRole != string(model.RoleAdmin) {
		t.Fatalf("unexpected role: %q", roomUsecase.scheduleRole)
	}
}

func TestCreateScheduleUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/00000000-0000-0000-0000-000000000010/schedule/create", strings.NewReader(`{}`))
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	rec := httptest.NewRecorder()

	roomHandler.CreateSchedule(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCreateScheduleInvalidRequest(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	testCases := []struct {
		name   string
		roomID string
		body   string
	}{
		{
			name:   "invalid_path_uuid",
			roomID: "invalid",
			body:   `{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`,
		},
		{
			name:   "room_id_mismatch",
			roomID: "00000000-0000-0000-0000-000000000010",
			body:   `{"roomId":"00000000-0000-0000-0000-000000000011","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`,
		},
		{
			name:   "invalid_time_format",
			roomID: "00000000-0000-0000-0000-000000000010",
			body:   `{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"24:00","endTime":"09:30"}`,
		},
		{
			name:   "unknown_field",
			roomID: "00000000-0000-0000-0000-000000000010",
			body:   `{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30","extra":"x"}`,
		},
		{
			name:   "invalid_request_id",
			roomID: "00000000-0000-0000-0000-000000000010",
			body:   `{"id":"not-a-uuid","roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`,
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/rooms/"+tc.roomID+"/schedule/create", strings.NewReader(tc.body))
			req = withRoomIDParam(req, tc.roomID)
			req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
			rec := httptest.NewRecorder()

			roomHandler.CreateSchedule(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}
		})
	}
}

func TestCreateScheduleForbidden(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{createScheduleErr: usecase.ErrForbidden}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/00000000-0000-0000-0000-000000000010/schedule/create",
		strings.NewReader(`{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`),
	)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateSchedule(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestCreateScheduleNotFound(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{createScheduleErr: model.ErrRoomNotFound}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/00000000-0000-0000-0000-000000000010/schedule/create",
		strings.NewReader(`{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`),
	)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateSchedule(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"ROOM_NOT_FOUND\",\"message\":\"room not found\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCreateScheduleConflict(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{createScheduleErr: model.ErrScheduleExists}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(
		http.MethodPost,
		"/rooms/00000000-0000-0000-0000-000000000010/schedule/create",
		strings.NewReader(`{"roomId":"00000000-0000-0000-0000-000000000010","daysOfWeek":[1],"startTime":"09:00","endTime":"09:30"}`),
	)
	req = withRoomIDParam(req, "00000000-0000-0000-0000-000000000010")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateSchedule(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"SCHEDULE_EXISTS\",\"message\":\"schedule for this room already exists and cannot be changed\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}
