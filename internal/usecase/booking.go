package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/platform/clock"

	"github.com/google/uuid"
)

var (
	ErrBookingInPast             = errors.New("booking slot is in the past")
	ErrSlotAlreadyBooked         = errors.New("slot already booked")
	ErrBookingOwnershipForbidden = errors.New("cannot cancel another user's booking")
)

type BookingCreator interface {
	CreateBooking(ctx context.Context, booking model.Booking, now time.Time) (*model.Booking, error)
}

type SlotStateReader interface {
	GetSlotState(ctx context.Context, slotID string) (model.SlotState, error)
}

type BookingCanceller interface {
	CancelBooking(ctx context.Context, bookingID, userID string, cancelledAt time.Time) (*model.Booking, error)
}

type BookingStateReader interface {
	GetBookingState(ctx context.Context, bookingID string) (model.BookingState, error)
}

type BookingLister interface {
	ListBookings(ctx context.Context, page, pageSize int) ([]model.Booking, int, error)
}

type UserBookingLister interface {
	ListUserFutureBookings(ctx context.Context, userID string, now time.Time) ([]model.Booking, error)
}

type ConferenceLinkCreator interface {
	CreateConferenceLink(ctx context.Context, bookingID string) (string, error)
}

type BookingConferenceLinkSaver interface {
	SaveConferenceLink(ctx context.Context, bookingID, conferenceLink string) (*model.Booking, bool, error)
}

type BookingUsecase interface {
	CreateBooking(ctx context.Context, role, userID, slotID string, createConferenceLink bool) (model.Booking, error)
	ListBookings(ctx context.Context, role string, page, pageSize int) ([]model.Booking, int, error)
	ListMyBookings(ctx context.Context, role, userID string) ([]model.Booking, error)
	CancelBooking(ctx context.Context, role, userID, bookingID string) (model.Booking, error)
}

type BookingDeps struct {
	BookingCreator     BookingCreator
	SlotStateReader    SlotStateReader
	BookingCanceller   BookingCanceller
	BookingStateReader BookingStateReader
	BookingLister      BookingLister
	UserBookingLister  UserBookingLister
	LinkCreator        ConferenceLinkCreator
	LinkSaver          BookingConferenceLinkSaver
}

type bookingUsecase struct {
	bookingCreator     BookingCreator
	slotStateReader    SlotStateReader
	bookingCanceller   BookingCanceller
	bookingStateReader BookingStateReader
	bookingLister      BookingLister
	userBookingLister  UserBookingLister
	linkCreator        ConferenceLinkCreator
	linkSaver          BookingConferenceLinkSaver
	clock              clock.Clock
	logger             *slog.Logger
}

func NewBookingUsecase(deps BookingDeps, clk clock.Clock, logger *slog.Logger) BookingUsecase {
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	return &bookingUsecase{
		bookingCreator:     deps.BookingCreator,
		slotStateReader:    deps.SlotStateReader,
		bookingCanceller:   deps.BookingCanceller,
		bookingStateReader: deps.BookingStateReader,
		bookingLister:      deps.BookingLister,
		userBookingLister:  deps.UserBookingLister,
		linkCreator:        deps.LinkCreator,
		linkSaver:          deps.LinkSaver,
		clock:              clk,
		logger:             logger,
	}
}

func (u *bookingUsecase) CreateBooking(
	ctx context.Context,
	role, userID, slotID string,
	createConferenceLink bool,
) (model.Booking, error) {
	if model.Role(role) != model.RoleUser {
		return model.Booking{}, ErrForbidden
	}

	now := u.clock.Now().UTC()
	booking := model.Booking{
		ID:     uuid.NewString(),
		SlotID: strings.TrimSpace(slotID),
		UserID: strings.TrimSpace(userID),
		Status: model.BookingStatusActive,
	}

	createdBooking, err := u.bookingCreator.CreateBooking(ctx, booking, now)
	if err != nil {
		return model.Booking{}, fmt.Errorf("create booking: %w", err)
	}

	if createdBooking != nil {
		return u.maybeAttachConferenceLink(ctx, *createdBooking, createConferenceLink)
	}

	slotState, err := u.slotStateReader.GetSlotState(ctx, booking.SlotID)
	if err != nil {
		if errors.Is(err, model.ErrSlotNotFound) {
			return model.Booking{}, err
		}

		return model.Booking{}, fmt.Errorf("get slot state: %w", err)
	}

	if slotState.StartAt.Before(now) {
		return model.Booking{}, ErrBookingInPast
	}

	if slotState.HasActiveBooking {
		return model.Booking{}, ErrSlotAlreadyBooked
	}

	retriedBooking, err := u.bookingCreator.CreateBooking(ctx, booking, now)
	if err != nil {
		return model.Booking{}, fmt.Errorf("retry create booking: %w", err)
	}

	if retriedBooking != nil {
		return u.maybeAttachConferenceLink(ctx, *retriedBooking, createConferenceLink)
	}

	return model.Booking{}, ErrSlotAlreadyBooked
}

func (u *bookingUsecase) maybeAttachConferenceLink(
	ctx context.Context,
	booking model.Booking,
	createConferenceLink bool,
) (model.Booking, error) {
	if !createConferenceLink || u.linkCreator == nil || u.linkSaver == nil {
		return booking, nil
	}

	conferenceLink, err := u.linkCreator.CreateConferenceLink(ctx, booking.ID)
	if err != nil {
		u.logger.Error("create conference link failed", slog.Any("error", err), slog.String("booking_id", booking.ID))
		return booking, nil
	}

	updatedBooking, _, err := u.linkSaver.SaveConferenceLink(ctx, booking.ID, conferenceLink)
	if err != nil {
		u.logger.Error("save conference link failed", slog.Any("error", err), slog.String("booking_id", booking.ID))
		return booking, nil
	}

	if updatedBooking == nil {
		return booking, nil
	}

	return *updatedBooking, nil
}

func (u *bookingUsecase) ListBookings(ctx context.Context, role string, page, pageSize int) ([]model.Booking, int, error) {
	if model.Role(role) != model.RoleAdmin {
		return nil, 0, ErrForbidden
	}

	bookings, total, err := u.bookingLister.ListBookings(ctx, page, pageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}

	return bookings, total, nil
}

func (u *bookingUsecase) ListMyBookings(ctx context.Context, role, userID string) ([]model.Booking, error) {
	if model.Role(role) != model.RoleUser {
		return nil, ErrForbidden
	}

	bookings, err := u.userBookingLister.ListUserFutureBookings(ctx, strings.TrimSpace(userID), u.clock.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("list my bookings: %w", err)
	}

	return bookings, nil
}

func (u *bookingUsecase) CancelBooking(ctx context.Context, role, userID, bookingID string) (model.Booking, error) {
	if model.Role(role) != model.RoleUser {
		return model.Booking{}, ErrForbidden
	}

	cancelledBooking, err := u.bookingCanceller.CancelBooking(
		ctx,
		strings.TrimSpace(bookingID),
		strings.TrimSpace(userID),
		u.clock.Now().UTC(),
	)
	if err != nil {
		return model.Booking{}, fmt.Errorf("cancel booking: %w", err)
	}

	if cancelledBooking != nil {
		return *cancelledBooking, nil
	}

	bookingState, err := u.bookingStateReader.GetBookingState(ctx, strings.TrimSpace(bookingID))
	if err != nil {
		if errors.Is(err, model.ErrBookingNotFound) {
			return model.Booking{}, err
		}

		return model.Booking{}, fmt.Errorf("get booking state: %w", err)
	}

	if bookingState.Booking.UserID != strings.TrimSpace(userID) {
		return model.Booking{}, ErrBookingOwnershipForbidden
	}

	if bookingState.Booking.Status == model.BookingStatusCancelled {
		return bookingState.Booking, nil
	}

	return model.Booking{}, fmt.Errorf("booking cancellation state is inconsistent")
}
