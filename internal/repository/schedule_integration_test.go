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

func TestRoomRepositoryCreateSchedule(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000001",
		Name:      "Room A",
		CreatedAt: now,
	})

	schedule := model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000010",
		RoomID:     "20000000-0000-0000-0000-000000000001",
		DaysOfWeek: []int{1, 3, 5},
		StartTime:  "09:00",
		EndTime:    "11:00",
	}

	createdSchedule, err := db.roomRepo.CreateSchedule(context.Background(), schedule)
	if err != nil {
		t.Fatalf("CreateSchedule returned error: %v", err)
	}

	if createdSchedule.ID != schedule.ID || createdSchedule.RoomID != schedule.RoomID {
		t.Fatalf("unexpected created schedule: %#v", createdSchedule)
	}

	if createdSchedule.CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt to be set")
	}
}

func TestRoomRepositoryCreateScheduleRoomNotFound(t *testing.T) {
	db := newIntegrationTestDB(t)

	_, err := db.roomRepo.CreateSchedule(context.Background(), model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000011",
		RoomID:     "20000000-0000-0000-0000-000000000099",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomRepositoryCreateScheduleAlreadyExists(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000002",
		Name:      "Room B",
		CreatedAt: now,
	})
	db.insertSchedule(t, model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000012",
		RoomID:     "20000000-0000-0000-0000-000000000002",
		DaysOfWeek: []int{2, 4},
		StartTime:  "10:00",
		EndTime:    "11:00",
		CreatedAt:  now,
	})

	_, err := db.roomRepo.CreateSchedule(context.Background(), model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000013",
		RoomID:     "20000000-0000-0000-0000-000000000002",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})
	if !errors.Is(err, model.ErrScheduleExists) {
		t.Fatalf("expected ErrScheduleExists, got %v", err)
	}
}

func TestRoomRepositoryGetScheduleByRoomID(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000003",
		Name:      "Room C",
		CreatedAt: now,
	})
	db.insertSchedule(t, model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000014",
		RoomID:     "20000000-0000-0000-0000-000000000003",
		DaysOfWeek: []int{5, 1, 3},
		StartTime:  "08:30",
		EndTime:    "10:00",
		CreatedAt:  now,
	})

	schedule, err := db.roomRepo.GetScheduleByRoomID(context.Background(), "20000000-0000-0000-0000-000000000003")
	if err != nil {
		t.Fatalf("GetScheduleByRoomID returned error: %v", err)
	}

	if schedule == nil {
		t.Fatalf("expected schedule, got nil")
	}

	if schedule.ID != "20000000-0000-0000-0000-000000000014" || schedule.StartTime != "08:30" || schedule.EndTime != "10:00" {
		t.Fatalf("unexpected schedule: %#v", schedule)
	}

	expectedDays := []int{5, 1, 3}
	if len(schedule.DaysOfWeek) != len(expectedDays) {
		t.Fatalf("unexpected days count: %#v", schedule.DaysOfWeek)
	}
	for i := range expectedDays {
		if schedule.DaysOfWeek[i] != expectedDays[i] {
			t.Fatalf("unexpected days order: %#v", schedule.DaysOfWeek)
		}
	}
}

func TestRoomRepositoryGetScheduleByRoomIDRoomWithoutSchedule(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000004",
		Name:      "Room D",
		CreatedAt: now,
	})

	schedule, err := db.roomRepo.GetScheduleByRoomID(context.Background(), "20000000-0000-0000-0000-000000000004")
	if err != nil {
		t.Fatalf("GetScheduleByRoomID returned error: %v", err)
	}

	if schedule != nil {
		t.Fatalf("expected nil schedule, got %#v", schedule)
	}
}

func TestRoomRepositoryGetScheduleByRoomIDRoomNotFound(t *testing.T) {
	db := newIntegrationTestDB(t)

	_, err := db.roomRepo.GetScheduleByRoomID(context.Background(), "20000000-0000-0000-0000-000000000099")
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomRepositoryListSchedules(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000010",
		Name:      "Room E",
		CreatedAt: now,
	})
	db.insertRoom(t, model.Room{
		ID:        "20000000-0000-0000-0000-000000000011",
		Name:      "Room F",
		CreatedAt: now,
	})
	db.insertSchedule(t, model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000020",
		RoomID:     "20000000-0000-0000-0000-000000000011",
		DaysOfWeek: []int{2, 4},
		StartTime:  "10:00",
		EndTime:    "12:00",
		CreatedAt:  now,
	})
	db.insertSchedule(t, model.Schedule{
		ID:         "20000000-0000-0000-0000-000000000021",
		RoomID:     "20000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1, 3, 5},
		StartTime:  "09:00",
		EndTime:    "11:00",
		CreatedAt:  now,
	})

	schedules, err := db.roomRepo.ListSchedules(context.Background())
	if err != nil {
		t.Fatalf("ListSchedules returned error: %v", err)
	}

	if len(schedules) != 2 {
		t.Fatalf("expected 2 schedules, got %d", len(schedules))
	}

	if schedules[0].RoomID != "20000000-0000-0000-0000-000000000010" || schedules[1].RoomID != "20000000-0000-0000-0000-000000000011" {
		t.Fatalf("unexpected schedule order: %#v", schedules)
	}

	if schedules[0].StartTime != "09:00" || schedules[1].EndTime != "12:00" {
		t.Fatalf("unexpected schedule mapping: %#v", schedules)
	}
}
