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

	"github.com/go-chi/chi/v5"
)

type stubRoomUsecase struct {
	createRoomResult     model.Room
	createRoomErr        error
	listRoomsResult      []model.Room
	listRoomsErr         error
	createScheduleResult model.Schedule
	createScheduleErr    error
	role                 string
	name                 string
	description          *string
	capacity             *int
	scheduleRole         string
	scheduleRoomID       string
	scheduleDaysOfWeek   []int
	scheduleStartTime    string
	scheduleEndTime      string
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

func (s *stubRoomUsecase) CreateSchedule(
	_ context.Context,
	role, roomID string,
	daysOfWeek []int,
	startTime, endTime string,
) (model.Schedule, error) {
	s.scheduleRole = role
	s.scheduleRoomID = roomID
	s.scheduleDaysOfWeek = append([]int(nil), daysOfWeek...)
	s.scheduleStartTime = startTime
	s.scheduleEndTime = endTime

	if s.createScheduleErr != nil {
		return model.Schedule{}, s.createScheduleErr
	}

	return s.createScheduleResult, nil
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
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room","description":"Quiet room","capacity":8}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleAdmin),
	}))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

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

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"   "}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}`))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCreateRoomUnknownField(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room","extra":"x"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomMultipleJSONObjects(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}{"name":"Another Room"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateRoomForbidden(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{createRoomErr: usecase.ErrForbidden}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Focus Room"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	roomHandler.CreateRoom(rec, req)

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
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	roomHandler.ListRooms(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"rooms\":[{\"id\":\"00000000-0000-0000-0000-000000000010\",\"name\":\"Focus Room\",\"description\":\"Quiet room\",\"capacity\":8,\"createdAt\":\"2026-03-21T12:00:00Z\"}]}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListRoomsUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	roomHandler := NewRoomHandler(&stubRoomUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()

	roomHandler.ListRooms(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListRoomsInternalError(t *testing.T) {
	t.Parallel()

	roomUsecase := &stubRoomUsecase{listRoomsErr: errors.New("boom")}
	roomHandler := NewRoomHandler(roomUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	roomHandler.ListRooms(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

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
}

func withRoomIDParam(req *http.Request, roomID string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("roomId", roomID)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}
