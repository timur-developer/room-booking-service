package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"test-backend-1-timur-developer/internal/authctx"
	platformjwt "test-backend-1-timur-developer/internal/platform/jwt"
	"test-backend-1-timur-developer/internal/usecase"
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

type tokenParser interface {
	ParseToken(token string) (platformjwt.Claims, error)
}

type subjectValidator interface {
	ValidateSubject(ctx context.Context, userID, role string) error
}

func Authenticator(logger *slog.Logger, parser tokenParser, validator subjectValidator) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := strings.TrimSpace(r.Header.Get("Authorization"))
			if header == "" {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
				return
			}

			claims, err := parser.ParseToken(parts[1])
			if err != nil {
				if errors.Is(err, platformjwt.ErrInvalidToken) {
					writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
					return
				}

				logger.Error("parse token failed", slog.Any("error", err))
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
				return
			}

			if err := validator.ValidateSubject(r.Context(), claims.UserID, claims.Role); err != nil {
				if errors.Is(err, usecase.ErrInvalidSubject) {
					writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
					return
				}

				logger.Error("validate subject failed", slog.Any("error", err), slog.String("user_id", claims.UserID), slog.String("role", claims.Role))
				writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
				return
			}

			ctx := authctx.WithSubject(r.Context(), authctx.Subject{
				UserID: claims.UserID,
				Role:   claims.Role,
			})

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		Error: errorBody{
			Code:    code,
			Message: message,
		},
	})
}
