package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
	logger      *slog.Logger
}

type dummyLoginRequest struct {
	Role string `json:"role"`
}

type dummyLoginResponse struct {
	Token string `json:"token"`
}

func NewAuthHandler(authUsecase usecase.AuthUsecase, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
		logger:      logger,
	}
}

func (h *AuthHandler) RegisterPublic(r chi.Router) {
	r.Method(http.MethodPost, "/dummyLogin", http.HandlerFunc(h.DummyLogin))
}

func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var request dummyLoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if _, ok := model.ParseRole(request.Role); !ok {
		_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	token, err := h.authUsecase.DummyLogin(r.Context(), request.Role)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidRole) {
			_ = writeError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		}

		h.logger.Error("dummy login failed", slog.Any("error", err), slog.String("role", request.Role))
		_ = writeError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := writeJSON(w, http.StatusOK, dummyLoginResponse{Token: token}); err != nil {
		h.logger.Error("encode dummy login response", slog.Any("error", err))
	}
}
