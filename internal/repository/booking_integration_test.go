//go:build integration
// +build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

func TestBookingRepositoryCreateBooking(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))

	createdBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000100",
		SlotID: futureSlot.ID,
		UserID: user.ID,
		Status: model.BookingStatusActive,
	}, now)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if createdBooking == nil {
		t.Fatalf("expected created booking, got nil")
	}

	if createdBooking.ID != "40000000-0000-0000-0000-000000000100" || createdBooking.Status != model.BookingStatusActive {
		t.Fatalf("unexpected booking: %#v", createdBooking)
	}
}

func TestBookingRepositoryCreateBookingSlotNotFound(t *testing.T) {
	db := newIntegrationTestDB(t)

	createdBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000101",
		SlotID: "40000000-0000-0000-0000-000000000199",
		UserID: "00000000-0000-0000-0000-000000000002",
		Status: model.BookingStatusActive,
	}, time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if createdBooking != nil {
		t.Fatalf("expected nil booking, got %#v", createdBooking)
	}
}

func TestBookingRepositoryCreateBookingSlotInPast(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	room, schedule, user, _ := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	pastSlot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000110",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      time.Date(2026, time.March, 24, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 24, 9, 30, 0, 0, time.UTC),
	}
	db.insertSlot(t, pastSlot, now)

	createdBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000111",
		SlotID: pastSlot.ID,
		UserID: user.ID,
		Status: model.BookingStatusActive,
	}, now)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if createdBooking != nil {
		t.Fatalf("expected nil booking for past slot, got %#v", createdBooking)
	}
}

func TestBookingRepositoryCreateBookingEnforcesActiveUniqueness(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))

	firstBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000120",
		SlotID: futureSlot.ID,
		UserID: user.ID,
		Status: model.BookingStatusActive,
	}, now)
	if err != nil {
		t.Fatalf("first CreateBooking returned error: %v", err)
	}
	if firstBooking == nil {
		t.Fatalf("expected first booking to be created")
	}

	secondBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000121",
		SlotID: futureSlot.ID,
		UserID: user.ID,
		Status: model.BookingStatusActive,
	}, now)
	if err != nil {
		t.Fatalf("second CreateBooking returned error: %v", err)
	}

	if secondBooking != nil {
		t.Fatalf("expected nil booking on active uniqueness conflict, got %#v", secondBooking)
	}
}

func TestBookingRepositoryCreateBookingAllowsBookingAfterCancelled(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	cancelledAt := now.Add(5 * time.Minute)
	db.insertBooking(t, model.Booking{
		ID:          "40000000-0000-0000-0000-000000000122",
		SlotID:      futureSlot.ID,
		UserID:      user.ID,
		Status:      model.BookingStatusCancelled,
		CreatedAt:   now,
		CancelledAt: &cancelledAt,
	})

	createdBooking, err := db.bookRepo.CreateBooking(context.Background(), model.Booking{
		ID:     "40000000-0000-0000-0000-000000000123",
		SlotID: futureSlot.ID,
		UserID: user.ID,
		Status: model.BookingStatusActive,
	}, now)
	if err != nil {
		t.Fatalf("CreateBooking returned error: %v", err)
	}

	if createdBooking == nil || createdBooking.ID != "40000000-0000-0000-0000-000000000123" {
		t.Fatalf("expected booking after cancelled, got %#v", createdBooking)
	}
}

func TestBookingRepositoryCancelBooking(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000130",
		SlotID:    futureSlot.ID,
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	})
	cancelledAt := now.Add(15 * time.Minute)

	cancelledBooking, err := db.bookRepo.CancelBooking(context.Background(), "40000000-0000-0000-0000-000000000130", user.ID, cancelledAt)
	if err != nil {
		t.Fatalf("CancelBooking returned error: %v", err)
	}

	if cancelledBooking == nil || cancelledBooking.Status != model.BookingStatusCancelled || cancelledBooking.CancelledAt == nil || !cancelledBooking.CancelledAt.Equal(cancelledAt) {
		t.Fatalf("unexpected cancelled booking: %#v", cancelledBooking)
	}

	secondCancel, err := db.bookRepo.CancelBooking(context.Background(), "40000000-0000-0000-0000-000000000130", user.ID, cancelledAt.Add(time.Minute))
	if err != nil {
		t.Fatalf("second CancelBooking returned error: %v", err)
	}

	if secondCancel != nil {
		t.Fatalf("expected nil booking on repeated cancel, got %#v", secondCancel)
	}
}

func TestBookingRepositoryGetBookingState(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000140",
		SlotID:    futureSlot.ID,
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	})

	state, err := db.bookRepo.GetBookingState(context.Background(), "40000000-0000-0000-0000-000000000140")
	if err != nil {
		t.Fatalf("GetBookingState returned error: %v", err)
	}

	if !state.Exists || state.Booking.ID != "40000000-0000-0000-0000-000000000140" {
		t.Fatalf("unexpected booking state: %#v", state)
	}

	_, err = db.bookRepo.GetBookingState(context.Background(), "40000000-0000-0000-0000-000000000141")
	if !errors.Is(err, model.ErrBookingNotFound) {
		t.Fatalf("expected ErrBookingNotFound, got %v", err)
	}
}

func TestBookingRepositorySaveConferenceLink(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000150",
		SlotID:    futureSlot.ID,
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	})
	firstLink := "https://conference.local/first"
	secondLink := "https://conference.local/second"

	updatedBooking, updated, err := db.bookRepo.SaveConferenceLink(context.Background(), "40000000-0000-0000-0000-000000000150", firstLink)
	if err != nil {
		t.Fatalf("SaveConferenceLink returned error: %v", err)
	}

	if !updated || updatedBooking == nil || updatedBooking.ConferenceLink == nil || *updatedBooking.ConferenceLink != firstLink {
		t.Fatalf("unexpected first update result: booking=%#v updated=%v", updatedBooking, updated)
	}

	existingBooking, updated, err := db.bookRepo.SaveConferenceLink(context.Background(), "40000000-0000-0000-0000-000000000150", secondLink)
	if err != nil {
		t.Fatalf("second SaveConferenceLink returned error: %v", err)
	}

	if updated || existingBooking == nil || existingBooking.ConferenceLink == nil || *existingBooking.ConferenceLink != firstLink {
		t.Fatalf("expected original link to be preserved, got booking=%#v updated=%v", existingBooking, updated)
	}

	_, _, err = db.bookRepo.SaveConferenceLink(context.Background(), "40000000-0000-0000-0000-000000000151", firstLink)
	if !errors.Is(err, model.ErrBookingNotFound) {
		t.Fatalf("expected ErrBookingNotFound, got %v", err)
	}
}

func TestBookingRepositoryListBookingsPagination(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000160",
		SlotID:    futureSlot.ID,
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now.Add(-3 * time.Minute),
	})
	cancelledAt := now.Add(30 * time.Second)
	db.insertBooking(t, model.Booking{
		ID:          "40000000-0000-0000-0000-000000000161",
		SlotID:      futureSlot.ID,
		UserID:      user.ID,
		Status:      model.BookingStatusCancelled,
		CreatedAt:   now.Add(-2 * time.Minute),
		CancelledAt: &cancelledAt,
	})
	db.insertSlot(t, model.Slot{
		ID:         "40000000-0000-0000-0000-000000000162",
		RoomID:     futureSlot.RoomID,
		ScheduleID: futureSlot.ScheduleID,
		Start:      futureSlot.Start.Add(time.Hour),
		End:        futureSlot.End.Add(time.Hour),
	}, now)
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000163",
		SlotID:    "40000000-0000-0000-0000-000000000162",
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now.Add(-time.Minute),
	})

	bookings, total, err := db.bookRepo.ListBookings(context.Background(), 2, 1)
	if err != nil {
		t.Fatalf("ListBookings returned error: %v", err)
	}

	if total != 3 {
		t.Fatalf("expected total=3, got %d", total)
	}

	if len(bookings) != 1 || bookings[0].ID != "40000000-0000-0000-0000-000000000161" {
		t.Fatalf("unexpected page result: %#v", bookings)
	}
}

func TestBookingRepositoryListBookingsTieBreakByID(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	_, _, user, futureSlot := setupBookingFixtures(t, db, now, time.Date(2026, time.April, 3, 9, 0, 0, 0, time.UTC))
	sameCreatedAt := time.Date(2026, time.March, 24, 11, 0, 0, 0, time.UTC)
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000170",
		SlotID:    futureSlot.ID,
		UserID:    user.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: sameCreatedAt,
	})
	db.insertSlot(t, model.Slot{
		ID:         "40000000-0000-0000-0000-000000000171",
		RoomID:     futureSlot.RoomID,
		ScheduleID: futureSlot.ScheduleID,
		Start:      futureSlot.Start.Add(time.Hour),
		End:        futureSlot.End.Add(time.Hour),
	}, now)
	cancelledAt := sameCreatedAt.Add(time.Minute)
	db.insertBooking(t, model.Booking{
		ID:          "40000000-0000-0000-0000-000000000172",
		SlotID:      "40000000-0000-0000-0000-000000000171",
		UserID:      user.ID,
		Status:      model.BookingStatusCancelled,
		CreatedAt:   sameCreatedAt,
		CancelledAt: &cancelledAt,
	})

	bookings, total, err := db.bookRepo.ListBookings(context.Background(), 1, 10)
	if err != nil {
		t.Fatalf("ListBookings returned error: %v", err)
	}

	if total != 2 {
		t.Fatalf("expected total=2, got %d", total)
	}

	if len(bookings) != 2 || bookings[0].ID != "40000000-0000-0000-0000-000000000172" || bookings[1].ID != "40000000-0000-0000-0000-000000000170" {
		t.Fatalf("unexpected booking order: %#v", bookings)
	}
}

func TestBookingRepositoryListUserFutureBookings(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	room := model.Room{
		ID:        "40000000-0000-0000-0000-000000000001",
		Name:      "Room A",
		CreatedAt: now,
	}
	schedule := model.Schedule{
		ID:         "40000000-0000-0000-0000-000000000010",
		RoomID:     room.ID,
		DaysOfWeek: []int{5},
		StartTime:  "09:00",
		EndTime:    "12:00",
		CreatedAt:  now,
	}
	userA := model.User{
		ID:        "40000000-0000-0000-0000-000000000020",
		Email:     "user-a@example.test",
		Role:      model.RoleUser,
		CreatedAt: now,
	}
	userB := model.User{
		ID:        "40000000-0000-0000-0000-000000000021",
		Email:     "user-b@example.test",
		Role:      model.RoleUser,
		CreatedAt: now,
	}
	futureActiveSlot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000180",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      now.Add(2 * time.Hour),
		End:        now.Add(150 * time.Minute),
	}
	futureCancelledSlot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000181",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      now.Add(3 * time.Hour),
		End:        now.Add(210 * time.Minute),
	}
	pastSlot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000182",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      now.Add(-2 * time.Hour),
		End:        now.Add(-90 * time.Minute),
	}
	otherUserSlot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000183",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      now.Add(4 * time.Hour),
		End:        now.Add(270 * time.Minute),
	}

	db.insertRoom(t, room)
	db.insertSchedule(t, schedule)
	db.insertUser(t, userA)
	db.insertUser(t, userB)
	db.insertSlot(t, futureActiveSlot, now)
	db.insertSlot(t, futureCancelledSlot, now)
	db.insertSlot(t, pastSlot, now)
	db.insertSlot(t, otherUserSlot, now)
	cancelledAt := now.Add(5 * time.Minute)
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000190",
		SlotID:    futureActiveSlot.ID,
		UserID:    userA.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	})
	db.insertBooking(t, model.Booking{
		ID:          "40000000-0000-0000-0000-000000000191",
		SlotID:      futureCancelledSlot.ID,
		UserID:      userA.ID,
		Status:      model.BookingStatusCancelled,
		CreatedAt:   now.Add(time.Minute),
		CancelledAt: &cancelledAt,
	})
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000192",
		SlotID:    pastSlot.ID,
		UserID:    userA.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now.Add(2 * time.Minute),
	})
	db.insertBooking(t, model.Booking{
		ID:        "40000000-0000-0000-0000-000000000193",
		SlotID:    otherUserSlot.ID,
		UserID:    userB.ID,
		Status:    model.BookingStatusActive,
		CreatedAt: now.Add(3 * time.Minute),
	})

	bookings, err := db.bookRepo.ListUserFutureBookings(context.Background(), userA.ID, now)
	if err != nil {
		t.Fatalf("ListUserFutureBookings returned error: %v", err)
	}

	if len(bookings) != 2 {
		t.Fatalf("expected 2 future bookings for user, got %#v", bookings)
	}

	if bookings[0].ID != "40000000-0000-0000-0000-000000000190" || bookings[1].ID != "40000000-0000-0000-0000-000000000191" {
		t.Fatalf("unexpected user future bookings: %#v", bookings)
	}

	if bookings[1].Status != model.BookingStatusCancelled {
		t.Fatalf("expected future cancelled booking to be included, got %#v", bookings[1])
	}
}

func setupBookingFixtures(
	t *testing.T,
	db *integrationTestDB,
	now time.Time,
	slotStart time.Time,
) (model.Room, model.Schedule, model.User, model.Slot) {
	t.Helper()

	room := model.Room{
		ID:        "40000000-0000-0000-0000-000000000001",
		Name:      "Room A",
		CreatedAt: now,
	}
	schedule := model.Schedule{
		ID:         "40000000-0000-0000-0000-000000000010",
		RoomID:     room.ID,
		DaysOfWeek: []int{5},
		StartTime:  "09:00",
		EndTime:    "10:00",
		CreatedAt:  now,
	}
	user := model.User{
		ID:        "40000000-0000-0000-0000-000000000020",
		Email:     "booking-user@example.test",
		Role:      model.RoleUser,
		CreatedAt: now,
	}
	slot := model.Slot{
		ID:         "40000000-0000-0000-0000-000000000030",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      slotStart,
		End:        slotStart.Add(30 * time.Minute),
	}

	db.insertRoom(t, room)
	db.insertSchedule(t, schedule)
	db.insertUser(t, user)
	db.insertSlot(t, slot, now)

	return room, schedule, user, slot
}
