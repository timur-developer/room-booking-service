package app

import (
	"net/http"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/config"
)

type stubHandler struct{}

func (h *stubHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {}

func TestNewServer_ConfiguresHTTPTimeouts(t *testing.T) {
	t.Parallel()

	handler := &stubHandler{}
	cfg := config.Config{
		HTTPAddr: ":8080",
	}

	server := NewServer(cfg, handler)

	if server.Addr != cfg.HTTPAddr {
		t.Fatalf("server.Addr = %q, want %q", server.Addr, cfg.HTTPAddr)
	}

	if server.Handler != handler {
		t.Fatalf("server.Handler = %v, want %v", server.Handler, handler)
	}

	if server.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("server.ReadHeaderTimeout = %s, want %s", server.ReadHeaderTimeout, 5*time.Second)
	}

	if server.ReadTimeout != 5*time.Second {
		t.Fatalf("server.ReadTimeout = %s, want %s", server.ReadTimeout, 5*time.Second)
	}

	if server.WriteTimeout != 10*time.Second {
		t.Fatalf("server.WriteTimeout = %s, want %s", server.WriteTimeout, 10*time.Second)
	}

	if server.IdleTimeout != 30*time.Second {
		t.Fatalf("server.IdleTimeout = %s, want %s", server.IdleTimeout, 30*time.Second)
	}
}
