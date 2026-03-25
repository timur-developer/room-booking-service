package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/httpx"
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

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type dummyLoginResponse struct {
	Token string `json:"token"`
}

type registerResponse struct {
	User userResponse `json:"user"`
}

type userResponse struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Role      string  `json:"role"`
	CreatedAt *string `json:"createdAt,omitempty"`
}

func NewAuthHandler(authUsecase usecase.AuthUsecase, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
		logger:      logger,
	}
}

func (h *AuthHandler) RegisterPublic(r chi.Router) {
	r.Method(http.MethodPost, "/register", http.HandlerFunc(h.Register))
	r.Method(http.MethodPost, "/login", http.HandlerFunc(h.Login))
	r.Method(http.MethodPost, "/dummyLogin", http.HandlerFunc(h.DummyLogin))
}

// Register godoc
//
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя и возвращает его данные.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerRegisterRequest true "Тело запроса регистрации"
// @Success 201 {object} SwaggerRegisterResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest

	if err := decodeStrictJSON(r.Body, &request); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	request.Email = strings.TrimSpace(request.Email)
	request.Role = strings.TrimSpace(request.Role)

	if request.Email == "" || strings.TrimSpace(request.Password) == "" || !isValidEmail(request.Email) {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if _, ok := model.ParseRole(request.Role); !ok {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	user, err := h.authUsecase.Register(r.Context(), request.Email, request.Password, request.Role)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidRole), errors.Is(err, model.ErrUserEmailAlreadyExists):
			_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		}

		h.logger.Error("register failed", slog.Any("error", err), slog.String("role", request.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusCreated, registerResponse{User: mapUser(user)}); err != nil {
		h.logger.Error("encode register response", slog.Any("error", err))
	}
}

// Login godoc
//
// @Summary Вход пользователя
// @Description Аутентифицирует пользователя по email и паролю.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerLoginRequest true "Тело запроса входа"
// @Success 200 {object} SwaggerTokenResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest

	if err := decodeStrictJSON(r.Body, &request); err != nil {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}

	request.Email = strings.TrimSpace(request.Email)

	if request.Email == "" || strings.TrimSpace(request.Password) == "" || !isValidEmail(request.Email) {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
		return
	}

	token, err := h.authUsecase.Login(r.Context(), request.Email, request.Password)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid credentials")
			return
		}

		h.logger.Error("login failed", slog.Any("error", err))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, dummyLoginResponse{Token: token}); err != nil {
		h.logger.Error("encode login response", slog.Any("error", err))
	}
}

// DummyLogin godoc
//
// @Summary Получить тестовый JWT по роли
// @Description Возвращает фиксированный тестовый JWT для роли admin или user.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body SwaggerDummyLoginRequest true "Тело запроса dummyLogin"
// @Success 200 {object} SwaggerTokenResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var request dummyLoginRequest

	if err := decodeStrictJSON(r.Body, &request); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	request.Role = strings.TrimSpace(request.Role)
	if _, ok := model.ParseRole(request.Role); !ok {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	token, err := h.authUsecase.DummyLogin(r.Context(), request.Role)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidRole) {
			_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		}

		h.logger.Error("dummy login failed", slog.Any("error", err), slog.String("role", request.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, dummyLoginResponse{Token: token}); err != nil {
		h.logger.Error("encode dummy login response", slog.Any("error", err))
	}
}

func decodeStrictJSON(body io.Reader, dst any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("multiple json values")
	}

	return nil
}

func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return false
	}

	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return false
	}

	domainParts := strings.Split(parts[1], ".")
	if len(domainParts) < 2 {
		return false
	}

	for _, part := range domainParts {
		if strings.TrimSpace(part) == "" {
			return false
		}
	}

	return true
}

func mapUser(user model.User) userResponse {
	createdAt := user.CreatedAt.UTC().Format(time.RFC3339)

	return userResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: &createdAt,
	}
}
