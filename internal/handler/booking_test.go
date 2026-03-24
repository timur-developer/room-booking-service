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

type stubBookingUsecase struct {
	createBookingResult  model.Booking
	createBookingErr     error
	createBookingRole    string
	createBookingUserID  string
	createBookingSlotID  string
	createConferenceLink bool

	listBookingsResult   []model.Booking
	listBookingsTotal    int
	listBookingsErr      error
	listBookingsRole     string
	listBookingsPage     int
	listBookingsPageSize int

	listMyBookingsResult []model.Booking
	listMyBookingsErr    error
	listMyBookingsRole   string
	listMyBookingsUserID string

	cancelBookingResult model.Booking
	cancelBookingErr    error
	cancelBookingRole   string
	cancelBookingUserID string
	cancelBookingID     string
}

func (s *stubBookingUsecase) CreateBooking(
	_ context.Context,
	role, userID, slotID string,
	createConferenceLink bool,
) (model.Booking, error) {
	s.createBookingRole = role
	s.createBookingUserID = userID
	s.createBookingSlotID = slotID
	s.createConferenceLink = createConferenceLink

	if s.createBookingErr != nil {
		return model.Booking{}, s.createBookingErr
	}

	return s.createBookingResult, nil
}

func (s *stubBookingUsecase) ListBookings(_ context.Context, role string, page, pageSize int) ([]model.Booking, int, error) {
	s.listBookingsRole = role
	s.listBookingsPage = page
	s.listBookingsPageSize = pageSize

	if s.listBookingsErr != nil {
		return nil, 0, s.listBookingsErr
	}

	return s.listBookingsResult, s.listBookingsTotal, nil
}

func (s *stubBookingUsecase) ListMyBookings(_ context.Context, role, userID string) ([]model.Booking, error) {
	s.listMyBookingsRole = role
	s.listMyBookingsUserID = userID

	if s.listMyBookingsErr != nil {
		return nil, s.listMyBookingsErr
	}

	return s.listMyBookingsResult, nil
}

func (s *stubBookingUsecase) CancelBooking(_ context.Context, role, userID, bookingID string) (model.Booking, error) {
	s.cancelBookingRole = role
	s.cancelBookingUserID = userID
	s.cancelBookingID = bookingID

	if s.cancelBookingErr != nil {
		return model.Booking{}, s.cancelBookingErr
	}

	return s.cancelBookingResult, nil
}

func withBookingIDParam(req *http.Request, bookingID string) *http.Request {
	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("bookingId", bookingID)

	return req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx))
}

func TestCreateBookingSuccess(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		createBookingResult: model.Booking{
			ID:        "00000000-0000-0000-0000-000000000040",
			SlotID:    "00000000-0000-0000-0000-000000000030",
			UserID:    "00000000-0000-0000-0000-000000000001",
			Status:    model.BookingStatusActive,
			CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"booking\":{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"active\",\"createdAt\":\"2026-03-23T08:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCreateBookingPassesConferenceLinkFlag(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		createBookingResult: model.Booking{
			ID:        "00000000-0000-0000-0000-000000000040",
			SlotID:    "00000000-0000-0000-0000-000000000030",
			UserID:    "00000000-0000-0000-0000-000000000001",
			Status:    model.BookingStatusActive,
			CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030","createConferenceLink":true}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if !bookingUsecase.createConferenceLink {
		t.Fatalf("expected createConferenceLink to be true")
	}
}

func TestCreateBookingSuccessWithConferenceLink(t *testing.T) {
	t.Parallel()

	conferenceLink := "https://conference.local/bookings/00000000-0000-0000-0000-000000000040"
	bookingUsecase := &stubBookingUsecase{
		createBookingResult: model.Booking{
			ID:             "00000000-0000-0000-0000-000000000040",
			SlotID:         "00000000-0000-0000-0000-000000000030",
			UserID:         "00000000-0000-0000-0000-000000000001",
			Status:         model.BookingStatusActive,
			ConferenceLink: &conferenceLink,
			CreatedAt:      time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030","createConferenceLink":true}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"booking\":{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"active\",\"conferenceLink\":\"https://conference.local/bookings/00000000-0000-0000-0000-000000000040\",\"createdAt\":\"2026-03-23T08:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCreateBookingWithoutConferenceLinkFieldWhenUsecaseReturnsNoLink(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		createBookingResult: model.Booking{
			ID:        "00000000-0000-0000-0000-000000000040",
			SlotID:    "00000000-0000-0000-0000-000000000030",
			UserID:    "00000000-0000-0000-0000-000000000001",
			Status:    model.BookingStatusActive,
			CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030","createConferenceLink":true}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"booking\":{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"active\",\"createdAt\":\"2026-03-23T08:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCreateBookingInvalidRequest(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"invalid"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateBookingUnknownField(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030","extra":"x"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateBookingRejectsNullConferenceLinkFlag(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030","createConferenceLink":null}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateBookingTrailingGarbage(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030"}{"slotId":"00000000-0000-0000-0000-000000000031"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestCreateBookingUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030"}`))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCreateBookingMapsUsecaseErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "forbidden", err: usecase.ErrForbidden, statusCode: http.StatusForbidden},
		{name: "past", err: usecase.ErrBookingInPast, statusCode: http.StatusBadRequest},
		{name: "not_found", err: model.ErrSlotNotFound, statusCode: http.StatusNotFound},
		{name: "conflict", err: usecase.ErrSlotAlreadyBooked, statusCode: http.StatusConflict},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bookingHandler := NewBookingHandler(&stubBookingUsecase{createBookingErr: tc.err}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
			req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030"}`))
			req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
			rec := httptest.NewRecorder()

			bookingHandler.CreateBooking(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected status %d, got %d", tc.statusCode, rec.Code)
			}
		})
	}
}

func TestCreateBookingInternalError(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{createBookingErr: errors.New("boom")}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"00000000-0000-0000-0000-000000000030"}`))
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.CreateBooking(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListBookingsSuccess(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		listBookingsResult: []model.Booking{
			{
				ID:        "00000000-0000-0000-0000-000000000040",
				SlotID:    "00000000-0000-0000-0000-000000000030",
				UserID:    "00000000-0000-0000-0000-000000000001",
				Status:    model.BookingStatusActive,
				CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
			},
		},
		listBookingsTotal: 7,
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=2&pageSize=3", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"bookings\":[{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"active\",\"createdAt\":\"2026-03-23T08:00:00Z\"}],\"pagination\":{\"page\":2,\"pageSize\":3,\"total\":7}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if bookingUsecase.listBookingsPage != 2 || bookingUsecase.listBookingsPageSize != 3 {
		t.Fatalf("unexpected pagination input: page=%d pageSize=%d", bookingUsecase.listBookingsPage, bookingUsecase.listBookingsPageSize)
	}
}

func TestListBookingsInvalidPagination(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=0", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestListBookingsInvalidPageSizeTooLarge(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list?pageSize=101", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestListBookingsUsesDefaultPagination(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if bookingUsecase.listBookingsPage != 1 || bookingUsecase.listBookingsPageSize != 20 {
		t.Fatalf("unexpected pagination input: page=%d pageSize=%d", bookingUsecase.listBookingsPage, bookingUsecase.listBookingsPageSize)
	}
}

func TestListBookingsInvalidNonIntegerPagination(t *testing.T) {
	t.Parallel()

	testCases := []string{
		"/bookings/list?page=abc",
		"/bookings/list?pageSize=abc",
	}

	for _, url := range testCases {
		url := url
		t.Run(url, func(t *testing.T) {
			t.Parallel()

			bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
			req := httptest.NewRequest(http.MethodGet, url, nil)
			req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
			rec := httptest.NewRecorder()

			bookingHandler.ListBookings(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
			}

			if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INVALID_REQUEST\",\"message\":\"invalid request\"}}\n" {
				t.Fatalf("unexpected body: %q", got)
			}
		})
	}
}

func TestListBookingsUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListBookingsForbiddenForUser(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{listBookingsErr: usecase.ErrForbidden}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"FORBIDDEN\",\"message\":\"forbidden\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListBookingsInternalError(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{listBookingsErr: errors.New("boom")}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleAdmin)}))
	rec := httptest.NewRecorder()

	bookingHandler.ListBookings(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListMyBookingsSuccess(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		listMyBookingsResult: []model.Booking{
			{
				ID:        "00000000-0000-0000-0000-000000000040",
				SlotID:    "00000000-0000-0000-0000-000000000030",
				UserID:    "00000000-0000-0000-0000-000000000001",
				Status:    model.BookingStatusCancelled,
				CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
			},
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.ListMyBookings(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"bookings\":[{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"cancelled\",\"createdAt\":\"2026-03-23T08:00:00Z\"}]}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestListMyBookingsForbiddenForAdmin(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{listMyBookingsErr: usecase.ErrForbidden}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleAdmin),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.ListMyBookings(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, rec.Code)
	}
}

func TestListMyBookingsUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	rec := httptest.NewRecorder()

	bookingHandler.ListMyBookings(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestListMyBookingsInternalError(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{listMyBookingsErr: errors.New("boom")}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.ListMyBookings(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCancelBookingSuccess(t *testing.T) {
	t.Parallel()

	bookingUsecase := &stubBookingUsecase{
		cancelBookingResult: model.Booking{
			ID:        "00000000-0000-0000-0000-000000000040",
			SlotID:    "00000000-0000-0000-0000-000000000030",
			UserID:    "00000000-0000-0000-0000-000000000001",
			Status:    model.BookingStatusCancelled,
			CreatedAt: time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC),
		},
	}
	bookingHandler := NewBookingHandler(bookingUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000040/cancel", nil)
	req = withBookingIDParam(req, "00000000-0000-0000-0000-000000000040")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CancelBooking(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"booking\":{\"id\":\"00000000-0000-0000-0000-000000000040\",\"slotId\":\"00000000-0000-0000-0000-000000000030\",\"userId\":\"00000000-0000-0000-0000-000000000001\",\"status\":\"cancelled\",\"createdAt\":\"2026-03-23T08:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCancelBookingMapsUsecaseErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		err        error
		statusCode int
		wantBody   string
	}{
		{
			name:       "forbidden_role",
			err:        usecase.ErrForbidden,
			statusCode: http.StatusForbidden,
			wantBody:   "{\"error\":{\"code\":\"FORBIDDEN\",\"message\":\"forbidden\"}}\n",
		},
		{
			name:       "forbidden_owner",
			err:        usecase.ErrBookingOwnershipForbidden,
			statusCode: http.StatusForbidden,
			wantBody:   "{\"error\":{\"code\":\"FORBIDDEN\",\"message\":\"cannot cancel another user's booking\"}}\n",
		},
		{
			name:       "not_found",
			err:        model.ErrBookingNotFound,
			statusCode: http.StatusNotFound,
			wantBody:   "{\"error\":{\"code\":\"BOOKING_NOT_FOUND\",\"message\":\"booking not found\"}}\n",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bookingHandler := NewBookingHandler(&stubBookingUsecase{cancelBookingErr: tc.err}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
			req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000040/cancel", nil)
			req = withBookingIDParam(req, "00000000-0000-0000-0000-000000000040")
			req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{Role: string(model.RoleUser)}))
			rec := httptest.NewRecorder()

			bookingHandler.CancelBooking(rec, req)

			if rec.Code != tc.statusCode {
				t.Fatalf("expected status %d, got %d", tc.statusCode, rec.Code)
			}

			if got := rec.Body.String(); got != tc.wantBody {
				t.Fatalf("unexpected body: %q", got)
			}
		})
	}
}

func TestCancelBookingInvalidBookingID(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/invalid/cancel", nil)
	req = withBookingIDParam(req, "invalid")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CancelBooking(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"BOOKING_NOT_FOUND\",\"message\":\"booking not found\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestCancelBookingUnauthorizedWithoutSubject(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000040/cancel", nil)
	req = withBookingIDParam(req, "00000000-0000-0000-0000-000000000040")
	rec := httptest.NewRecorder()

	bookingHandler.CancelBooking(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestCancelBookingInternalError(t *testing.T) {
	t.Parallel()

	bookingHandler := NewBookingHandler(&stubBookingUsecase{cancelBookingErr: errors.New("boom")}, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	req := httptest.NewRequest(http.MethodPost, "/bookings/00000000-0000-0000-0000-000000000040/cancel", nil)
	req = withBookingIDParam(req, "00000000-0000-0000-0000-000000000040")
	req = req.WithContext(authctx.WithSubject(req.Context(), authctx.Subject{
		UserID: "00000000-0000-0000-0000-000000000001",
		Role:   string(model.RoleUser),
	}))
	rec := httptest.NewRecorder()

	bookingHandler.CancelBooking(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}
