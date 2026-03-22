package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type stubBookingRepository struct {
	createBookingResults []*model.Booking
	createBookingErr     error
	createBookingCalls   int
	createBookingInput   []model.Booking
	createBookingNow     []time.Time

	slotState       model.SlotState
	slotStateErr    error
	slotStateSlotID string

	cancelBookingResults []*model.Booking
	cancelBookingErr     error
	cancelBookingCalls   int
	cancelBookingID      string
	cancelBookingUserID  string
	cancelBookingAt      time.Time

	bookingState          model.BookingState
	bookingStateErr       error
	bookingStateBookingID string

	listBookingsResult   []model.Booking
	listBookingsTotal    int
	listBookingsErr      error
	listBookingsPage     int
	listBookingsPageSize int

	listMyBookingsResult []model.Booking
	listMyBookingsErr    error
	listMyBookingsUserID string
	listMyBookingsNow    time.Time
}

func (s *stubBookingRepository) CreateBooking(_ context.Context, booking model.Booking, now time.Time) (*model.Booking, error) {
	s.createBookingCalls++
	s.createBookingInput = append(s.createBookingInput, booking)
	s.createBookingNow = append(s.createBookingNow, now)

	if s.createBookingErr != nil {
		return nil, s.createBookingErr
	}

	index := s.createBookingCalls - 1
	if index >= 0 && index < len(s.createBookingResults) {
		return s.createBookingResults[index], nil
	}

	return nil, nil
}

func (s *stubBookingRepository) GetSlotState(_ context.Context, slotID string) (model.SlotState, error) {
	s.slotStateSlotID = slotID

	if s.slotStateErr != nil {
		return model.SlotState{}, s.slotStateErr
	}

	return s.slotState, nil
}

func (s *stubBookingRepository) CancelBooking(_ context.Context, bookingID, userID string, cancelledAt time.Time) (*model.Booking, error) {
	s.cancelBookingCalls++
	s.cancelBookingID = bookingID
	s.cancelBookingUserID = userID
	s.cancelBookingAt = cancelledAt

	if s.cancelBookingErr != nil {
		return nil, s.cancelBookingErr
	}

	index := s.cancelBookingCalls - 1
	if index >= 0 && index < len(s.cancelBookingResults) {
		return s.cancelBookingResults[index], nil
	}

	return nil, nil
}

func (s *stubBookingRepository) GetBookingState(_ context.Context, bookingID string) (model.BookingState, error) {
	s.bookingStateBookingID = bookingID

	if s.bookingStateErr != nil {
		return model.BookingState{}, s.bookingStateErr
	}

	return s.bookingState, nil
}

func (s *stubBookingRepository) ListBookings(_ context.Context, page, pageSize int) ([]model.Booking, int, error) {
	s.listBookingsPage = page
	s.listBookingsPageSize = pageSize

	if s.listBookingsErr != nil {
		return nil, 0, s.listBookingsErr
	}

	return s.listBookingsResult, s.listBookingsTotal, nil
}

func (s *stubBookingRepository) ListUserFutureBookings(_ context.Context, userID string, now time.Time) ([]model.Booking, error) {
	s.listMyBookingsUserID = userID
	s.listMyBookingsNow = now

	if s.listMyBookingsErr != nil {
		return nil, s.listMyBookingsErr
	}

	return s.listMyBookingsResult, nil
}

func newBookingUsecaseForTests(repo *stubBookingRepository, now time.Time) BookingUsecase {
	return NewBookingUsecase(repo, repo, repo, repo, repo, repo, fakeClock{now: now})
}

func TestBookingUsecaseCreateBookingSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	expected := &model.Booking{
		ID:        "00000000-0000-0000-0000-000000000040",
		SlotID:    "00000000-0000-0000-0000-000000000030",
		UserID:    "00000000-0000-0000-0000-000000000001",
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	}
	repo := &stubBookingRepository{createBookingResults: []*model.Booking{expected}}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	booking, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if booking.ID != expected.ID {
		t.Fatalf("unexpected booking: %#v", booking)
	}

	if repo.createBookingCalls != 1 {
		t.Fatalf("expected 1 create call, got %d", repo.createBookingCalls)
	}
}

func TestBookingUsecaseCreateBookingForbiddenForAdmin(t *testing.T) {
	t.Parallel()

	bookingUsecase := newBookingUsecaseForTests(&stubBookingRepository{}, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleAdmin),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestBookingUsecaseCreateBookingSlotNotFound(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		createBookingResults: []*model.Booking{nil},
		slotStateErr:         model.ErrSlotNotFound,
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if !errors.Is(err, model.ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound, got %v", err)
	}
}

func TestBookingUsecaseCreateBookingSlotInPast(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		createBookingResults: []*model.Booking{nil},
		slotState: model.SlotState{
			Exists:  true,
			StartAt: now.Add(-time.Minute),
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if !errors.Is(err, ErrBookingInPast) {
		t.Fatalf("expected ErrBookingInPast, got %v", err)
	}
}

func TestBookingUsecaseCreateBookingSlotAlreadyBooked(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		createBookingResults: []*model.Booking{nil},
		slotState: model.SlotState{
			Exists:           true,
			StartAt:          now.Add(30 * time.Minute),
			HasActiveBooking: true,
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if !errors.Is(err, ErrSlotAlreadyBooked) {
		t.Fatalf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}

func TestBookingUsecaseCreateBookingRetrySuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	expected := &model.Booking{
		ID:        "00000000-0000-0000-0000-000000000040",
		SlotID:    "00000000-0000-0000-0000-000000000030",
		UserID:    "00000000-0000-0000-0000-000000000001",
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	}
	repo := &stubBookingRepository{
		createBookingResults: []*model.Booking{nil, expected},
		slotState: model.SlotState{
			Exists:  true,
			StartAt: now.Add(30 * time.Minute),
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	booking, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if booking.ID != expected.ID {
		t.Fatalf("unexpected booking: %#v", booking)
	}

	if repo.createBookingCalls != 2 {
		t.Fatalf("expected 2 create calls, got %d", repo.createBookingCalls)
	}
}

func TestBookingUsecaseCreateBookingRetryConflict(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		createBookingResults: []*model.Booking{nil, nil},
		slotState: model.SlotState{
			Exists:  true,
			StartAt: now.Add(30 * time.Minute),
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CreateBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000030",
		false,
	)
	if !errors.Is(err, ErrSlotAlreadyBooked) {
		t.Fatalf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}

func TestBookingUsecaseListBookingsSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		listBookingsResult: []model.Booking{
			{ID: "00000000-0000-0000-0000-000000000040"},
		},
		listBookingsTotal: 7,
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	bookings, total, err := bookingUsecase.ListBookings(context.Background(), string(model.RoleAdmin), 2, 3)
	if err != nil {
		t.Fatalf("ListBookings returned error: %v", err)
	}

	if total != 7 || len(bookings) != 1 {
		t.Fatalf("unexpected result: total=%d bookings=%#v", total, bookings)
	}

	if repo.listBookingsPage != 2 || repo.listBookingsPageSize != 3 {
		t.Fatalf("unexpected pagination input: page=%d pageSize=%d", repo.listBookingsPage, repo.listBookingsPageSize)
	}
}

func TestBookingUsecaseListMyBookingsSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		listMyBookingsResult: []model.Booking{
			{ID: "00000000-0000-0000-0000-000000000040", Status: model.BookingStatusActive},
			{ID: "00000000-0000-0000-0000-000000000041", Status: model.BookingStatusCancelled},
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	bookings, err := bookingUsecase.ListMyBookings(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
	)
	if err != nil {
		t.Fatalf("ListMyBookings returned error: %v", err)
	}

	if len(bookings) != 2 {
		t.Fatalf("unexpected bookings: %#v", bookings)
	}

	if repo.listMyBookingsUserID != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("unexpected user id: %q", repo.listMyBookingsUserID)
	}

	if !repo.listMyBookingsNow.Equal(now) {
		t.Fatalf("unexpected now: %v", repo.listMyBookingsNow)
	}
}

func TestBookingUsecaseListMyBookingsForbiddenForAdmin(t *testing.T) {
	t.Parallel()

	bookingUsecase := newBookingUsecaseForTests(&stubBookingRepository{}, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := bookingUsecase.ListMyBookings(
		context.Background(),
		string(model.RoleAdmin),
		"00000000-0000-0000-0000-000000000001",
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestBookingUsecaseCancelBookingSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	cancelledAt := now
	expected := &model.Booking{
		ID:          "00000000-0000-0000-0000-000000000040",
		SlotID:      "00000000-0000-0000-0000-000000000030",
		UserID:      "00000000-0000-0000-0000-000000000001",
		Status:      model.BookingStatusCancelled,
		CreatedAt:   now.Add(-time.Hour),
		CancelledAt: &cancelledAt,
	}
	repo := &stubBookingRepository{
		cancelBookingResults: []*model.Booking{expected},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	booking, err := bookingUsecase.CancelBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000040",
	)
	if err != nil {
		t.Fatalf("CancelBooking returned error: %v", err)
	}

	if booking.Status != model.BookingStatusCancelled {
		t.Fatalf("unexpected booking: %#v", booking)
	}

	if repo.cancelBookingID != "00000000-0000-0000-0000-000000000040" {
		t.Fatalf("unexpected booking id: %q", repo.cancelBookingID)
	}
}

func TestBookingUsecaseCancelBookingIdempotent(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	cancelledAt := now.Add(-time.Minute)
	repo := &stubBookingRepository{
		cancelBookingResults: []*model.Booking{nil},
		bookingState: model.BookingState{
			Exists: true,
			Booking: model.Booking{
				ID:          "00000000-0000-0000-0000-000000000040",
				SlotID:      "00000000-0000-0000-0000-000000000030",
				UserID:      "00000000-0000-0000-0000-000000000001",
				Status:      model.BookingStatusCancelled,
				CancelledAt: &cancelledAt,
			},
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	booking, err := bookingUsecase.CancelBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000040",
	)
	if err != nil {
		t.Fatalf("CancelBooking returned error: %v", err)
	}

	if booking.Status != model.BookingStatusCancelled {
		t.Fatalf("unexpected booking: %#v", booking)
	}
}

func TestBookingUsecaseCancelBookingForbiddenForForeignBooking(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		cancelBookingResults: []*model.Booking{nil},
		bookingState: model.BookingState{
			Exists: true,
			Booking: model.Booking{
				ID:     "00000000-0000-0000-0000-000000000040",
				UserID: "00000000-0000-0000-0000-000000000002",
				Status: model.BookingStatusActive,
			},
		},
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CancelBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000040",
	)
	if !errors.Is(err, ErrBookingOwnershipForbidden) {
		t.Fatalf("expected ErrBookingOwnershipForbidden, got %v", err)
	}
}

func TestBookingUsecaseCancelBookingNotFound(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)
	repo := &stubBookingRepository{
		cancelBookingResults: []*model.Booking{nil},
		bookingStateErr:      model.ErrBookingNotFound,
	}
	bookingUsecase := newBookingUsecaseForTests(repo, now)

	_, err := bookingUsecase.CancelBooking(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000040",
	)
	if !errors.Is(err, model.ErrBookingNotFound) {
		t.Fatalf("expected ErrBookingNotFound, got %v", err)
	}
}

func TestBookingUsecaseCancelBookingForbiddenForAdmin(t *testing.T) {
	t.Parallel()

	bookingUsecase := newBookingUsecaseForTests(&stubBookingRepository{}, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := bookingUsecase.CancelBooking(
		context.Background(),
		string(model.RoleAdmin),
		"00000000-0000-0000-0000-000000000001",
		"00000000-0000-0000-0000-000000000040",
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}
