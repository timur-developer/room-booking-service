package app

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/handler"
	platformjwt "test-backend-1-timur-developer/internal/platform/jwt"
)

type stubTokenParser struct {
	claims platformjwt.Claims
	err    error
}

func (s stubTokenParser) ParseToken(string) (platformjwt.Claims, error) {
	if s.err != nil {
		return platformjwt.Claims{}, s.err
	}

	return s.claims, nil
}

func TestAuthenticatorMissingAuthorization(t *testing.T) {
	t.Parallel()

	handler := Authenticator(stubTokenParser{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}

	if got := rec.Body.String(); got != "{\"error\":{\"code\":\"UNAUTHORIZED\",\"message\":\"unauthorized\"}}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestAuthenticatorInvalidAuthorizationFormat(t *testing.T) {
	t.Parallel()

	handler := Authenticator(stubTokenParser{})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req.Header.Set("Authorization", "bad")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthenticatorInvalidToken(t *testing.T) {
	t.Parallel()

	handler := Authenticator(stubTokenParser{err: platformjwt.ErrInvalidToken})(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("next handler should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}

func TestAuthenticatorSuccess(t *testing.T) {
	t.Parallel()

	handler := Authenticator(stubTokenParser{
		claims: platformjwt.Claims{
			UserID: "user-id",
			Role:   "admin",
		},
	})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject, ok := authctx.SubjectFromContext(r.Context())
		if !ok {
			t.Fatal("expected auth subject in context")
		}

		if subject.UserID != "user-id" || subject.Role != "admin" {
			t.Fatalf("unexpected subject: %+v", subject)
		}

		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
}

func TestNewRouterWithAuthMiddlewareStillServesInfo(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		Authenticator(stubTokenParser{err: errors.New("should not be called")}),
		handler.Info(slog.New(slog.NewJSONHandler(io.Discard, nil))),
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
	)
	req := httptest.NewRequest(http.MethodGet, "/_info", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
