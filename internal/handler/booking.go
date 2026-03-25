package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/authctx"
	"test-backend-1-timur-developer/internal/httpx"
	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	defaultBookingsPage     = 1
	defaultBookingsPageSize = 20
	maxBookingsPageSize     = 100
)

type BookingHandler struct {
	bookingUsecase usecase.BookingUsecase
	logger         *slog.Logger
}

type createBookingRequest struct {
	SlotID               string       `json:"slotId"`
	CreateConferenceLink optionalBool `json:"createConferenceLink"`
}

type bookingResponse struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"`
	ConferenceLink *string `json:"conferenceLink,omitempty"`
	CreatedAt      *string `json:"createdAt,omitempty"`
}

type createBookingResponse struct {
	Booking bookingResponse `json:"booking"`
}

type listBookingsResponse struct {
	Bookings   []bookingResponse  `json:"bookings"`
	Pagination paginationResponse `json:"pagination"`
}

type listMyBookingsResponse struct {
	Bookings []bookingResponse `json:"bookings"`
}

type cancelBookingResponse struct {
	Booking bookingResponse `json:"booking"`
}

type paginationResponse struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type optionalBool struct {
	value bool
}

func (b *optionalBool) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return errors.New("null is not allowed")
	}

	return json.Unmarshal(data, &b.value)
}

func NewBookingHandler(bookingUsecase usecase.BookingUsecase, logger *slog.Logger) *BookingHandler {
	return &BookingHandler{
		bookingUsecase: bookingUsecase,
		logger:         logger,
	}
}

func (h *BookingHandler) RegisterProtected(r chi.Router) {
	r.Method(http.MethodPost, "/bookings/create", http.HandlerFunc(h.CreateBooking))
	r.Method(http.MethodGet, "/bookings/list", http.HandlerFunc(h.ListBookings))
	r.Method(http.MethodGet, "/bookings/my", http.HandlerFunc(h.ListMyBookings))
	r.Method(http.MethodPost, "/bookings/{bookingId}/cancel", http.HandlerFunc(h.CancelBooking))
}

// CreateBooking godoc
//
// @Summary Создать бронь
// @Description Создаёт бронь на слот. Доступно только для роли user. Conference link опционально и не влияет на успешный коммит брони.
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SwaggerCreateBookingRequest true "Тело запроса создания брони"
// @Success 201 {object} SwaggerCreateBookingResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 404 {object} SwaggerErrorResponse
// @Failure 409 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	var request createBookingRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	request.SlotID = strings.TrimSpace(request.SlotID)
	if _, err := uuid.Parse(request.SlotID); err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	booking, err := h.bookingUsecase.CreateBooking(
		r.Context(),
		subject.Role,
		subject.UserID,
		request.SlotID,
		request.CreateConferenceLink.value,
	)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrForbidden):
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		case errors.Is(err, usecase.ErrBookingInPast):
			_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
			return
		case errors.Is(err, model.ErrSlotNotFound):
			_ = httpx.WriteError(w, http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found")
			return
		case errors.Is(err, usecase.ErrSlotAlreadyBooked):
			_ = httpx.WriteError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked")
			return
		}

		h.logger.Error("create booking failed", slog.Any("error", err), slog.String("slot_id", request.SlotID), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusCreated, createBookingResponse{Booking: mapBooking(booking)}); err != nil {
		h.logger.Error("encode create booking response", slog.Any("error", err))
	}
}

// ListBookings godoc
//
// @Summary Список всех броней
// @Description Возвращает список всех броней с пагинацией. Доступно только для роли admin.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Номер страницы" minimum(1) default(1)
// @Param pageSize query int false "Размер страницы" minimum(1) maximum(100) default(20)
// @Success 200 {object} SwaggerListBookingsResponse
// @Failure 400 {object} SwaggerErrorResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	page, pageSize, err := parseBookingsPagination(r)
	if err != nil {
		_ = httpx.WriteError(w, http.StatusBadRequest, errorCodeInvalidRequest, "invalid request")
		return
	}

	bookings, total, err := h.bookingUsecase.ListBookings(r.Context(), subject.Role, page, pageSize)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		}

		h.logger.Error("list bookings failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	responseBookings := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		responseBookings = append(responseBookings, mapBooking(booking))
	}

	if err := httpx.WriteJSON(w, http.StatusOK, listBookingsResponse{
		Bookings: responseBookings,
		Pagination: paginationResponse{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}); err != nil {
		h.logger.Error("encode list bookings response", slog.Any("error", err))
	}
}

// ListMyBookings godoc
//
// @Summary Список моих броней
// @Description Возвращает только брони текущего пользователя на будущие слоты. Доступно только для роли user.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} SwaggerListMyBookingsResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	bookings, err := h.bookingUsecase.ListMyBookings(r.Context(), subject.Role, subject.UserID)
	if err != nil {
		if errors.Is(err, usecase.ErrForbidden) {
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		}

		h.logger.Error("list my bookings failed", slog.Any("error", err), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	responseBookings := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		responseBookings = append(responseBookings, mapBooking(booking))
	}

	if err := httpx.WriteJSON(w, http.StatusOK, listMyBookingsResponse{Bookings: responseBookings}); err != nil {
		h.logger.Error("encode list my bookings response", slog.Any("error", err))
	}
}

// CancelBooking godoc
//
// @Summary Отменить бронь
// @Description Отменяет бронь текущего пользователя. Операция идемпотентна для уже отменённых собственных броней.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Идентификатор брони" format(uuid)
// @Success 200 {object} SwaggerCancelBookingResponse
// @Failure 401 {object} SwaggerErrorResponse
// @Failure 403 {object} SwaggerErrorResponse
// @Failure 404 {object} SwaggerErrorResponse
// @Failure 500 {object} SwaggerInternalErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	subject, ok := authctx.SubjectFromContext(r.Context())
	if !ok {
		_ = httpx.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
		return
	}

	bookingID := strings.TrimSpace(chi.URLParam(r, "bookingId"))
	if _, err := uuid.Parse(bookingID); err != nil {
		_ = httpx.WriteError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
		return
	}

	booking, err := h.bookingUsecase.CancelBooking(r.Context(), subject.Role, subject.UserID, bookingID)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrBookingOwnershipForbidden):
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "cannot cancel another user's booking")
			return
		case errors.Is(err, usecase.ErrForbidden):
			_ = httpx.WriteError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
			return
		case errors.Is(err, model.ErrBookingNotFound):
			_ = httpx.WriteError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
			return
		}

		h.logger.Error("cancel booking failed", slog.Any("error", err), slog.String("booking_id", bookingID), slog.String("user_id", subject.UserID), slog.String("role", subject.Role))
		_ = httpx.WriteError(w, http.StatusInternalServerError, errorCodeInternal, "internal server error")
		return
	}

	if err := httpx.WriteJSON(w, http.StatusOK, cancelBookingResponse{Booking: mapBooking(booking)}); err != nil {
		h.logger.Error("encode cancel booking response", slog.Any("error", err))
	}
}

func parseBookingsPagination(r *http.Request) (int, int, error) {
	page := defaultBookingsPage
	pageSize := defaultBookingsPageSize

	if rawPage := strings.TrimSpace(r.URL.Query().Get("page")); rawPage != "" {
		parsedPage, err := strconv.Atoi(rawPage)
		if err != nil || parsedPage < 1 {
			return 0, 0, errors.New("invalid page")
		}

		page = parsedPage
	}

	if rawPageSize := strings.TrimSpace(r.URL.Query().Get("pageSize")); rawPageSize != "" {
		parsedPageSize, err := strconv.Atoi(rawPageSize)
		if err != nil || parsedPageSize < 1 || parsedPageSize > maxBookingsPageSize {
			return 0, 0, errors.New("invalid page size")
		}

		pageSize = parsedPageSize
	}

	return page, pageSize, nil
}

func mapBooking(booking model.Booking) bookingResponse {
	createdAt := booking.CreatedAt.UTC().Format(time.RFC3339)

	return bookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      &createdAt,
	}
}
