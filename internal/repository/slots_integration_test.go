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

func TestRoomRepositoryCreateSlotsIdempotent(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	room := model.Room{
		ID:        "30000000-0000-0000-0000-000000000001",
		Name:      "Room A",
		CreatedAt: now,
	}
	schedule := model.Schedule{
		ID:         "30000000-0000-0000-0000-000000000010",
		RoomID:     room.ID,
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
		CreatedAt:  now,
	}
	slotA := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000020",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      time.Date(2026, time.March, 30, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 30, 9, 30, 0, 0, time.UTC),
	}
	slotB := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000021",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      time.Date(2026, time.March, 30, 9, 30, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 30, 10, 0, 0, 0, time.UTC),
	}

	db.insertRoom(t, room)
	db.insertSchedule(t, schedule)

	if err := db.roomRepo.CreateSlots(context.Background(), []model.Slot{slotA, slotB}); err != nil {
		t.Fatalf("CreateSlots returned error: %v", err)
	}

	if err := db.roomRepo.CreateSlots(context.Background(), []model.Slot{
		{
			ID:         "30000000-0000-0000-0000-000000000022",
			RoomID:     room.ID,
			ScheduleID: schedule.ID,
			Start:      slotA.Start,
			End:        slotA.End,
		},
	}); err != nil {
		t.Fatalf("second CreateSlots returned error: %v", err)
	}

	var count int
	if err := db.pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM slots WHERE room_id = $1`, room.ID).Scan(&count); err != nil {
		t.Fatalf("count slots: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected 2 slots, got %d", count)
	}
}

func TestRoomRepositoryCountSlotsForDayUsesUTCBounds(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	room := model.Room{
		ID:        "30000000-0000-0000-0000-000000000002",
		Name:      "Room B",
		CreatedAt: now,
	}
	schedule := model.Schedule{
		ID:         "30000000-0000-0000-0000-000000000011",
		RoomID:     room.ID,
		DaysOfWeek: []int{2},
		StartTime:  "00:00",
		EndTime:    "02:00",
		CreatedAt:  now,
	}
	dayStart := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)

	db.insertRoom(t, room)
	db.insertSchedule(t, schedule)
	db.insertSlot(t, model.Slot{
		ID:         "30000000-0000-0000-0000-000000000030",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart.Add(-30 * time.Minute),
		End:        dayStart,
	}, now)
	db.insertSlot(t, model.Slot{
		ID:         "30000000-0000-0000-0000-000000000031",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart,
		End:        dayStart.Add(30 * time.Minute),
	}, now)
	db.insertSlot(t, model.Slot{
		ID:         "30000000-0000-0000-0000-000000000032",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart.Add(24 * time.Hour),
		End:        dayStart.Add(24*time.Hour + 30*time.Minute),
	}, now)

	count, err := db.roomRepo.CountSlotsForDay(context.Background(), room.ID, dayStart, dayStart.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("CountSlotsForDay returned error: %v", err)
	}

	if count != 1 {
		t.Fatalf("expected 1 slot in day window, got %d", count)
	}
}

func TestRoomRepositoryListAvailableSlots(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	room := model.Room{
		ID:        "30000000-0000-0000-0000-000000000003",
		Name:      "Room C",
		CreatedAt: now,
	}
	otherRoom := model.Room{
		ID:        "30000000-0000-0000-0000-000000000004",
		Name:      "Room D",
		CreatedAt: now,
	}
	schedule := model.Schedule{
		ID:         "30000000-0000-0000-0000-000000000012",
		RoomID:     room.ID,
		DaysOfWeek: []int{3},
		StartTime:  "09:00",
		EndTime:    "11:00",
		CreatedAt:  now,
	}
	otherSchedule := model.Schedule{
		ID:         "30000000-0000-0000-0000-000000000013",
		RoomID:     otherRoom.ID,
		DaysOfWeek: []int{3},
		StartTime:  "09:00",
		EndTime:    "11:00",
		CreatedAt:  now,
	}
	dayStart := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	freeSlot := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000040",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart.Add(9 * time.Hour),
		End:        dayStart.Add(9*time.Hour + 30*time.Minute),
	}
	activeBookedSlot := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000041",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart.Add(10 * time.Hour),
		End:        dayStart.Add(10*time.Hour + 30*time.Minute),
	}
	cancelledSlot := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000042",
		RoomID:     room.ID,
		ScheduleID: schedule.ID,
		Start:      dayStart.Add(10*time.Hour + 30*time.Minute),
		End:        dayStart.Add(11 * time.Hour),
	}
	otherRoomSlot := model.Slot{
		ID:         "30000000-0000-0000-0000-000000000043",
		RoomID:     otherRoom.ID,
		ScheduleID: otherSchedule.ID,
		Start:      dayStart.Add(9 * time.Hour),
		End:        dayStart.Add(9*time.Hour + 30*time.Minute),
	}

	db.insertRoom(t, room)
	db.insertRoom(t, otherRoom)
	db.insertSchedule(t, schedule)
	db.insertSchedule(t, otherSchedule)
	db.insertUser(t, model.User{
		ID:        "30000000-0000-0000-0000-000000000050",
		Email:     "slot-user@example.test",
		Role:      model.RoleUser,
		CreatedAt: now,
	})
	db.insertSlot(t, freeSlot, now)
	db.insertSlot(t, activeBookedSlot, now)
	db.insertSlot(t, cancelledSlot, now)
	db.insertSlot(t, otherRoomSlot, now)
	cancelledAt := now.Add(5 * time.Minute)
	db.insertBooking(t, model.Booking{
		ID:        "30000000-0000-0000-0000-000000000060",
		SlotID:    activeBookedSlot.ID,
		UserID:    "30000000-0000-0000-0000-000000000050",
		Status:    model.BookingStatusActive,
		CreatedAt: now,
	})
	db.insertBooking(t, model.Booking{
		ID:          "30000000-0000-0000-0000-000000000061",
		SlotID:      cancelledSlot.ID,
		UserID:      "30000000-0000-0000-0000-000000000050",
		Status:      model.BookingStatusCancelled,
		CreatedAt:   now,
		CancelledAt: &cancelledAt,
	})

	slots, err := db.roomRepo.ListAvailableSlots(context.Background(), room.ID, dayStart, dayStart.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 2 {
		t.Fatalf("expected 2 available slots, got %#v", slots)
	}

	if slots[0].ID != freeSlot.ID || slots[1].ID != cancelledSlot.ID {
		t.Fatalf("unexpected available slots: %#v", slots)
	}
}

func TestRoomRepositoryLockSlotGenerationTimeout(t *testing.T) {
	db := newIntegrationTestDB(t)

	roomID := "30000000-0000-0000-0000-000000000099"
	dayStart := time.Date(2026, time.April, 2, 0, 0, 0, 0, time.UTC)
	lockAcquired := make(chan struct{})
	releaseFirstTx := make(chan struct{})
	firstErrCh := make(chan error, 1)

	go func() {
		firstErrCh <- db.txManager.WithinTx(context.Background(), func(txCtx context.Context) error {
			if err := db.roomRepo.LockSlotGeneration(txCtx, roomID, dayStart); err != nil {
				return err
			}

			close(lockAcquired)
			<-releaseFirstTx

			return nil
		})
	}()

	select {
	case <-lockAcquired:
	case err := <-firstErrCh:
		t.Fatalf("first transaction failed before lock acquisition: %v", err)
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first transaction to acquire advisory lock")
	}

	secondErr := db.txManager.WithinTx(context.Background(), func(txCtx context.Context) error {
		if err := db.roomRepo.SetLockTimeout(txCtx, 50*time.Millisecond); err != nil {
			return err
		}

		return db.roomRepo.LockSlotGeneration(txCtx, roomID, dayStart)
	})

	close(releaseFirstTx)

	if err := <-firstErrCh; err != nil {
		t.Fatalf("first transaction returned error: %v", err)
	}

	if !errors.Is(secondErr, model.ErrSlotGenerationTimeout) {
		t.Fatalf("expected ErrSlotGenerationTimeout, got %v", secondErr)
	}
}
