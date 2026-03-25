package app

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"test-backend-1-timur-developer/internal/handler"
)

func TestNewRouterInfo(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		nil,
		handler.Info(slog.New(slog.NewJSONHandler(io.Discard, nil))),
		nil,
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/_info", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if got := rec.Body.String(); got != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestNewRouterInfoAcceptsPost(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		nil,
		handler.Info(slog.New(slog.NewJSONHandler(io.Discard, nil))),
		nil,
		nil,
	)
	req := httptest.NewRequest(http.MethodPost, "/_info", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", got)
	}

	if got := rec.Body.String(); got != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected body: %q", got)
	}
}

func TestNewRouterDummyLoginIsPublic(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		nil,
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		func(r chi.Router) {
			r.Method(http.MethodPost, "/dummyLogin", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{\"token\":\"test-token\"}\n"))
			}))
		},
		nil,
	)
	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestNewRouterRegisterIsPublic(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		nil,
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		func(r chi.Router) {
			r.Method(http.MethodPost, "/register", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
			}))
		},
		nil,
	)
	req := httptest.NewRequest(http.MethodPost, "/register", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
}

func TestNewRouterLoginIsPublic(t *testing.T) {
	t.Parallel()

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		nil,
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
		func(r chi.Router) {
			r.Method(http.MethodPost, "/login", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
		},
		nil,
	)
	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestNewRouterPublicRoutesBypassAuthMiddleware(t *testing.T) {
	t.Parallel()

	middlewareCalls := 0
	authMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			middlewareCalls++
			next.ServeHTTP(w, r)
		})
	}

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		authMiddleware,
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		func(r chi.Router) {
			r.Method(http.MethodPost, "/register", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
			}))
			r.Method(http.MethodPost, "/login", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			r.Method(http.MethodPost, "/dummyLogin", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			r.Method(http.MethodGet, "/swagger/*", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
		},
		func(r chi.Router) {
			r.Method(http.MethodPost, "/rooms/create", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			r.Method(http.MethodGet, "/rooms/list", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
		},
	)

	infoReq := httptest.NewRequest(http.MethodGet, "/_info", nil)
	infoRec := httptest.NewRecorder()
	router.ServeHTTP(infoRec, infoReq)

	dummyLoginReq := httptest.NewRequest(http.MethodPost, "/dummyLogin", nil)
	dummyLoginRec := httptest.NewRecorder()
	router.ServeHTTP(dummyLoginRec, dummyLoginReq)

	registerReq := httptest.NewRequest(http.MethodPost, "/register", nil)
	registerRec := httptest.NewRecorder()
	router.ServeHTTP(registerRec, registerReq)

	loginReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)

	swaggerReq := httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	swaggerRec := httptest.NewRecorder()
	router.ServeHTTP(swaggerRec, swaggerReq)

	if middlewareCalls != 0 {
		t.Fatalf("expected auth middleware not to be called, got %d calls", middlewareCalls)
	}
}

func TestNewRouterRoomsRoutesUseAuthMiddleware(t *testing.T) {
	t.Parallel()

	middlewareCalls := 0
	authMiddleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			middlewareCalls++
			next.ServeHTTP(w, r)
		})
	}

	router := NewRouter(
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
		authMiddleware,
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}),
		func(r chi.Router) {
			r.Method(http.MethodPost, "/dummyLogin", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
		},
		func(r chi.Router) {
			r.Method(http.MethodPost, "/rooms/create", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
			}))
			r.Method(http.MethodGet, "/rooms/list", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
		},
	)

	createReq := httptest.NewRequest(http.MethodPost, "/rooms/create", nil)
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	listReq := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	if middlewareCalls != 2 {
		t.Fatalf("expected auth middleware to be called twice, got %d", middlewareCalls)
	}
}

func TestAccessLogLogsRecoveredPanic(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	router := chi.NewRouter()
	router.Use(chimiddleware.RequestID)
	router.Use(AccessLog(logger))
	router.Use(chimiddleware.Recoverer)
	router.Get("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	output := logs.String()
	if !strings.Contains(output, "\"msg\":\"http panic recovered\"") {
		t.Fatalf("expected panic log entry, got %q", output)
	}

	if !strings.Contains(output, "\"msg\":\"http request\"") {
		t.Fatalf("expected request log entry, got %q", output)
	}

	if !strings.Contains(output, "\"status\":500") {
		t.Fatalf("expected status 500 in request log, got %q", output)
	}
}
