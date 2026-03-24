//go:build integration
// +build integration

package e2e

import (
	"testing"
	"time"
)

func TestE2ECreateRoomScheduleAndBooking(t *testing.T) {
	env := newE2EEnv(t)

	adminToken := env.dummyLogin(t, "admin")
	userToken := env.dummyLogin(t, "user")
	targetDate := nextUTCDay(nowUTC())
	room := env.createRoom(t, adminToken, "E2E Room "+roomNameSuffix())
	schedule := env.createSchedule(t, adminToken, room.Room.ID, targetDate)
	slots := env.listSlots(t, userToken, room.Room.ID, targetDate)

	if room.Room.ID == "" {
		t.Fatal("expected non-empty room.id")
	}

	if schedule.Schedule.ID == "" {
		t.Fatal("expected non-empty schedule.id")
	}

	if schedule.Schedule.RoomID != room.Room.ID {
		t.Fatalf("expected schedule.roomId=%s, got %s", room.Room.ID, schedule.Schedule.RoomID)
	}

	if len(schedule.Schedule.DaysOfWeek) != 1 || schedule.Schedule.DaysOfWeek[0] != apiDayOfWeek(targetDate) {
		t.Fatalf("unexpected schedule daysOfWeek: %#v", schedule.Schedule.DaysOfWeek)
	}

	if schedule.Schedule.StartTime != scheduleStart || schedule.Schedule.EndTime != scheduleEnd {
		t.Fatalf("unexpected schedule window: %s-%s", schedule.Schedule.StartTime, schedule.Schedule.EndTime)
	}

	if len(slots.Slots) == 0 {
		t.Fatalf("expected non-empty slots list for %s", targetDate.Format("2006-01-02"))
	}

	selectedSlot := slots.Slots[0]
	if selectedSlot.ID == "" {
		t.Fatal("expected non-empty slot.id")
	}

	if selectedSlot.RoomID != room.Room.ID {
		t.Fatalf("expected slot.roomId=%s, got %s", room.Room.ID, selectedSlot.RoomID)
	}

	booking := env.createBooking(t, userToken, selectedSlot.ID)
	if booking.Booking.ID == "" {
		t.Fatal("expected non-empty booking.id")
	}

	if booking.Booking.SlotID != selectedSlot.ID {
		t.Fatalf("expected booking.slotId=%s, got %s", selectedSlot.ID, booking.Booking.SlotID)
	}

	if booking.Booking.UserID != userSystemID {
		t.Fatalf("expected booking.userId=%s, got %s", userSystemID, booking.Booking.UserID)
	}

	if booking.Booking.Status != "active" {
		t.Fatalf("expected booking.status=active, got %s", booking.Booking.Status)
	}

	myBookings := env.listMyBookings(t, userToken)
	found := false
	for _, item := range myBookings.Bookings {
		if item.ID == booking.Booking.ID {
			found = true

			if item.SlotID != selectedSlot.ID {
				t.Fatalf("expected my booking slotId=%s, got %s", selectedSlot.ID, item.SlotID)
			}

			if item.UserID != userSystemID {
				t.Fatalf("expected my booking userId=%s, got %s", userSystemID, item.UserID)
			}

			if item.Status != "active" {
				t.Fatalf("expected my booking status=active, got %s", item.Status)
			}
		}
	}

	if !found {
		t.Fatalf("expected booking %s in /bookings/my, got [%s]", booking.Booking.ID, bookingIDs(myBookings.Bookings))
	}
}

func TestE2ECancelBookingIsIdempotent(t *testing.T) {
	env := newE2EEnv(t)

	userToken, slotID, booking := prepareBookingFlow(t, env)

	if booking.Booking.ID == "" {
		t.Fatal("expected non-empty booking.id")
	}

	firstCancel := env.cancelBooking(t, userToken, booking.Booking.ID)
	if firstCancel.Booking.ID != booking.Booking.ID {
		t.Fatalf("expected cancelled booking.id=%s, got %s", booking.Booking.ID, firstCancel.Booking.ID)
	}

	if firstCancel.Booking.SlotID != slotID {
		t.Fatalf("expected cancelled booking.slotId=%s, got %s", slotID, firstCancel.Booking.SlotID)
	}

	if firstCancel.Booking.UserID != userSystemID {
		t.Fatalf("expected cancelled booking.userId=%s, got %s", userSystemID, firstCancel.Booking.UserID)
	}

	if firstCancel.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled booking.status=cancelled, got %s", firstCancel.Booking.Status)
	}

	secondCancel := env.cancelBooking(t, userToken, booking.Booking.ID)
	if secondCancel.Booking.ID != booking.Booking.ID {
		t.Fatalf("expected repeated cancel booking.id=%s, got %s", booking.Booking.ID, secondCancel.Booking.ID)
	}

	if secondCancel.Booking.SlotID != slotID {
		t.Fatalf("expected repeated cancel booking.slotId=%s, got %s", slotID, secondCancel.Booking.SlotID)
	}

	if secondCancel.Booking.UserID != userSystemID {
		t.Fatalf("expected repeated cancel booking.userId=%s, got %s", userSystemID, secondCancel.Booking.UserID)
	}

	if secondCancel.Booking.Status != "cancelled" {
		t.Fatalf("expected repeated cancel booking.status=cancelled, got %s", secondCancel.Booking.Status)
	}
}

func nowUTC() time.Time {
	return time.Now().UTC()
}
