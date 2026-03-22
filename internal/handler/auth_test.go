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
)

type stubAuthUsecase struct {
	token string
	err   error
	role  string
	calls int
}

func (s *stubAuthUsecase) DummyLogin(_ context.Context, role string) (string, error) {
	s.calls++
	s.role = role

	if s.err != nil {
		return "", s.err
	}

	return s.token, nil
}

func TestDummyLoginSuccess(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{token: "test-token"}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if got := rec.Body.String(); got != "{\"token\":\"test-token\"}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if authUsecase.role != "admin" {
		t.Fatalf("unexpected role: %q", authUsecase.role)
	}
}

func TestDummyLoginMalformedJSON(t *testing.T) {
	t.Parallel()

	authHandler := NewAuthHandler(&stubAuthUsecase{}, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INVALID_REQUEST\",\"message\":\"invalid request\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestDummyLoginMissingRole(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.calls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.calls)
	}
}

func TestDummyLoginEmptyRole(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":""}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.calls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.calls)
	}
}

func TestDummyLoginInvalidRole(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"manager"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.calls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.calls)
	}
}

func TestDummyLoginUnknownField(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin","extra":"x"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.calls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.calls)
	}
}

func TestDummyLoginMultipleJSONObjects(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin"}{"role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.calls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.calls)
	}
}

func TestDummyLoginInternalError(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{err: errors.New("boom")}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}
