package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

func TestRoomUsecaseListAvailableSlotsNoSchedule(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 0 {
		t.Fatalf("expected empty slots, got %#v", slots)
	}
}

func TestRoomUsecaseListAvailableSlotsRoomNotFound(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{scheduleByRoomIDErr: model.ErrRoomNotFound}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsPastDate(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 24, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 0 {
		t.Fatalf("expected empty slots, got %#v", slots)
	}

	if len(repo.createSlots) != 0 {
		t.Fatalf("expected no materialized slots, got %d", len(repo.createSlots))
	}
}

func TestRoomUsecaseListAvailableSlotsDayNotInSchedule(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{2},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 0 {
		t.Fatalf("expected empty slots, got %#v", slots)
	}

	if len(repo.createSlots) != 0 {
		t.Fatalf("expected no materialized slots, got %d", len(repo.createSlots))
	}
}

func TestRoomUsecaseListAvailableSlotsSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listSlots: []model.Slot{
			{
				ID:         "00000000-0000-0000-0000-000000000030",
				RoomID:     "00000000-0000-0000-0000-000000000010",
				ScheduleID: "00000000-0000-0000-0000-000000000020",
				Start:      time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
				End:        time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
			},
		},
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 || slots[0].ID != "00000000-0000-0000-0000-000000000030" {
		t.Fatalf("unexpected slots: %#v", slots)
	}

	if len(repo.createSlots) != 2 {
		t.Fatalf("expected 2 materialized slots, got %d", len(repo.createSlots))
	}

	if repo.listSlotsRoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("unexpected room id in list slots call: %q", repo.listSlotsRoomID)
	}

	if !repo.listSlotsFrom.Equal(time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected list from: %v", repo.listSlotsFrom)
	}
}

func TestRoomUsecaseListAvailableSlotsCreateSlotsError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("create slots failed")
	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		createSlotsErr: repoErr,
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped create slots error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsListError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("list slots failed")
	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listSlotsErr: repoErr,
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped list slots error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsInvalidPersistedSchedule(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:15",
		},
	}
	roomUsecase := newRoomUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}

	if len(repo.createSlots) != 0 {
		t.Fatalf("expected no materialized slots, got %d", len(repo.createSlots))
	}
}

func TestRoomUsecaseListAvailableSlotsFiltersPastSlotsForCurrentDay(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "11:00",
		},
		listSlots: []model.Slot{
			{
				ID:         "00000000-0000-0000-0000-000000000031",
				RoomID:     "00000000-0000-0000-0000-000000000010",
				ScheduleID: "00000000-0000-0000-0000-000000000020",
				Start:      time.Date(2026, time.March, 23, 10, 0, 0, 0, time.UTC),
				End:        time.Date(2026, time.March, 23, 10, 30, 0, 0, time.UTC),
			},
		},
	}
	now := time.Date(2026, time.March, 23, 9, 45, 0, 0, time.UTC)
	roomUsecase := newRoomUsecaseForTests(repo, now)

	slots, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 {
		t.Fatalf("unexpected slots: %#v", slots)
	}

	if !repo.listSlotsFrom.Equal(now) {
		t.Fatalf("expected list from %v, got %v", now, repo.listSlotsFrom)
	}

	if !repo.listSlotsTo.Equal(time.Date(2026, time.March, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected list to: %v", repo.listSlotsTo)
	}
}
