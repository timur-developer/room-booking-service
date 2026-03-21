package app

import (
	"log/slog"
	"net/http"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type accessLogFormatter struct {
	logger *slog.Logger
}

func (f *accessLogFormatter) NewLogEntry(r *http.Request) chimiddleware.LogEntry {
	return &accessLogEntry{
		logger: f.logger,
		req:    r,
	}
}

type accessLogEntry struct {
	logger *slog.Logger
	req    *http.Request
}

func (e *accessLogEntry) Write(status, bytes int, _ http.Header, elapsed time.Duration, _ interface{}) {
	e.logger.Info(
		"http request",
		slog.String("method", e.req.Method),
		slog.String("path", e.req.URL.Path),
		slog.Int("status", status),
		slog.Int("bytes", bytes),
		slog.String("request_id", chimiddleware.GetReqID(e.req.Context())),
		slog.Duration("duration", elapsed),
	)
}

func (e *accessLogEntry) Panic(v interface{}, stack []byte) {
	e.logger.Error(
		"http panic recovered",
		slog.String("method", e.req.Method),
		slog.String("path", e.req.URL.Path),
		slog.String("request_id", chimiddleware.GetReqID(e.req.Context())),
		slog.Any("panic", v),
		slog.String("stack", string(stack)),
	)
}

func AccessLog(logger *slog.Logger) func(http.Handler) http.Handler {
	return chimiddleware.RequestLogger(&accessLogFormatter{logger: logger})
}
