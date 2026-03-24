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

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"
)

type stubAuthUsecase struct {
	dummyLoginToken string
	dummyLoginErr   error
	dummyLoginRole  string
	dummyLoginCalls int

	registerUser     model.User
	registerErr      error
	registerEmail    string
	registerPassword string
	registerRole     string
	registerCalls    int

	loginToken    string
	loginErr      error
	loginEmail    string
	loginPassword string
	loginCalls    int
}

func (s *stubAuthUsecase) DummyLogin(_ context.Context, role string) (string, error) {
	s.dummyLoginCalls++
	s.dummyLoginRole = role

	if s.dummyLoginErr != nil {
		return "", s.dummyLoginErr
	}

	return s.dummyLoginToken, nil
}

func (s *stubAuthUsecase) Register(_ context.Context, email, password, role string) (model.User, error) {
	s.registerCalls++
	s.registerEmail = email
	s.registerPassword = password
	s.registerRole = role

	if s.registerErr != nil {
		return model.User{}, s.registerErr
	}

	return s.registerUser, nil
}

func (s *stubAuthUsecase) Login(_ context.Context, email, password string) (string, error) {
	s.loginCalls++
	s.loginEmail = email
	s.loginPassword = password

	if s.loginErr != nil {
		return "", s.loginErr
	}

	return s.loginToken, nil
}

func TestRegisterSuccess(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{
		registerUser: model.User{
			ID:        "00000000-0000-0000-0000-000000000010",
			Email:     "user@example.com",
			Role:      model.RoleUser,
			CreatedAt: time.Date(2026, time.March, 23, 10, 0, 0, 0, time.UTC),
		},
	}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"User@Example.com","password":"secret123","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if authUsecase.registerEmail != "User@Example.com" {
		t.Fatalf("unexpected email passed to usecase: %q", authUsecase.registerEmail)
	}

	if authUsecase.registerPassword != "secret123" {
		t.Fatalf("unexpected password passed to usecase: %q", authUsecase.registerPassword)
	}

	if got := rec.Body.String(); got != "{\"user\":{\"id\":\"00000000-0000-0000-0000-000000000010\",\"email\":\"user@example.com\",\"role\":\"user\",\"createdAt\":\"2026-03-23T10:00:00Z\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestRegisterPassesPasswordExactlyAsProvided(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{
		registerUser: model.User{
			ID:        "00000000-0000-0000-0000-000000000010",
			Email:     "user@example.com",
			Role:      model.RoleUser,
			CreatedAt: time.Date(2026, time.March, 23, 10, 0, 0, 0, time.UTC),
		},
	}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":" pass ","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	if authUsecase.registerPassword != " pass " {
		t.Fatalf("unexpected password passed to usecase: %q", authUsecase.registerPassword)
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{registerErr: model.ErrUserEmailAlreadyExists}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":"secret123","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INVALID_REQUEST\",\"message\":\"invalid request\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestRegisterInvalidEmail(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"invalid","password":"secret123","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.registerCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.registerCalls)
	}
}

func TestRegisterInvalidEmailDomainWithoutDot(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@gmail","password":"secret123","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.registerCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.registerCalls)
	}
}

func TestRegisterUnknownField(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":"secret123","role":"user","extra":"x"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.registerCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.registerCalls)
	}
}

func TestRegisterWhitespaceOnlyPassword(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":"   ","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.registerCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.registerCalls)
	}
}

func TestRegisterTrailingGarbage(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":"secret123","role":"user"}{"email":"other@example.com","password":"secret123","role":"user"}`))
	rec := httptest.NewRecorder()

	authHandler.Register(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}

	if authUsecase.registerCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.registerCalls)
	}
}

func TestLoginSuccess(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{loginToken: "test-token"}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"secret123"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"token\":\"test-token\"}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestLoginPassesPasswordExactlyAsProvided(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{loginToken: "test-token"}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":" pass "}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if authUsecase.loginPassword != " pass " {
		t.Fatalf("unexpected password passed to usecase: %q", authUsecase.loginPassword)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{loginErr: usecase.ErrInvalidCredentials}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"secret123"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"invalid credentials\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestLoginInvalidPayload(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"bad","password":"secret123"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"invalid credentials\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if authUsecase.loginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.loginCalls)
	}
}

func TestLoginWhitespaceOnlyPassword(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"   "}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"invalid credentials\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if authUsecase.loginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.loginCalls)
	}
}

func TestLoginInvalidEmailDomainWithoutDot(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@gmail","password":"secret123"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"invalid credentials\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if authUsecase.loginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.loginCalls)
	}
}

func TestLoginUnknownField(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"secret123","extra":"x"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"invalid credentials\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}

	if authUsecase.loginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.loginCalls)
	}
}

func TestLoginInternalError(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{loginErr: errors.New("boom")}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"secret123"}`))
	rec := httptest.NewRecorder()

	authHandler.Login(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"INTERNAL_ERROR\",\"message\":\"internal server error\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestDummyLoginSuccess(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{dummyLoginToken: "test-token"}
	authHandler := NewAuthHandler(authUsecase, slog.New(slog.NewJSONHandler(io.Discard, nil)))

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin"}`))
	rec := httptest.NewRecorder()

	authHandler.DummyLogin(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if authUsecase.dummyLoginRole != "admin" {
		t.Fatalf("unexpected role: %q", authUsecase.dummyLoginRole)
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

	if authUsecase.dummyLoginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.dummyLoginCalls)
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

	if authUsecase.dummyLoginCalls != 0 {
		t.Fatalf("usecase should not be called, got %d calls", authUsecase.dummyLoginCalls)
	}
}

func TestDummyLoginInternalError(t *testing.T) {
	t.Parallel()

	authUsecase := &stubAuthUsecase{dummyLoginErr: errors.New("boom")}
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
