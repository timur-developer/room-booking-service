package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

func TestRoomUsecaseCreateScheduleSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	schedule, err := roomUsecase.CreateSchedule(
		context.Background(),
		string(model.RoleAdmin),
		"00000000-0000-0000-0000-000000000010",
		[]int{5, 1, 3},
		"9:00",
		"10:30",
	)
	if err != nil {
		t.Fatalf("CreateSchedule returned error: %v", err)
	}

	if schedule.ID == "" {
		t.Fatal("expected schedule id to be generated")
	}

	if schedule.StartTime != "09:00" || schedule.EndTime != "10:30" {
		t.Fatalf("unexpected normalized times: %#v", schedule)
	}

	if !reflect.DeepEqual(schedule.DaysOfWeek, []int{1, 3, 5}) {
		t.Fatalf("unexpected days of week: %#v", schedule.DaysOfWeek)
	}

	if repo.createSchedule.RoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("unexpected room id: %q", repo.createSchedule.RoomID)
	}

	if !reflect.DeepEqual(repo.createSchedule.DaysOfWeek, []int{1, 3, 5}) {
		t.Fatalf("unexpected repository days of week: %#v", repo.createSchedule.DaysOfWeek)
	}
}

func TestRoomUsecaseCreateScheduleForbidden(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.CreateSchedule(
		context.Background(),
		string(model.RoleUser),
		"00000000-0000-0000-0000-000000000010",
		[]int{1, 2},
		"09:00",
		"10:00",
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestRoomUsecaseCreateScheduleInvalidDays(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	testCases := []struct {
		name       string
		daysOfWeek []int
	}{
		{name: "empty", daysOfWeek: nil},
		{name: "duplicate", daysOfWeek: []int{1, 1}},
		{name: "out_of_range", daysOfWeek: []int{0, 2}},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := roomUsecase.CreateSchedule(
				context.Background(),
				string(model.RoleAdmin),
				"00000000-0000-0000-0000-000000000010",
				tc.daysOfWeek,
				"09:00",
				"10:00",
			)
			if !errors.Is(err, ErrInvalidSchedule) {
				t.Fatalf("expected ErrInvalidSchedule, got %v", err)
			}
		})
	}
}

func TestRoomUsecaseCreateScheduleInvalidWindow(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	testCases := []struct {
		name      string
		startTime string
		endTime   string
	}{
		{name: "same_time", startTime: "09:00", endTime: "09:00"},
		{name: "reverse_time", startTime: "10:00", endTime: "09:00"},
		{name: "not_multiple_of_30", startTime: "09:00", endTime: "10:15"},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := roomUsecase.CreateSchedule(
				context.Background(),
				string(model.RoleAdmin),
				"00000000-0000-0000-0000-000000000010",
				[]int{1, 2},
				tc.startTime,
				tc.endTime,
			)
			if !errors.Is(err, ErrInvalidSchedule) {
				t.Fatalf("expected ErrInvalidSchedule, got %v", err)
			}
		})
	}
}

func TestRoomUsecaseCreateScheduleRepositoryErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		err  error
	}{
		{name: "room_not_found", err: model.ErrRoomNotFound},
		{name: "schedule_exists", err: model.ErrScheduleExists},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			repo := &stubRoomRepository{createScheduleErr: tc.err}
			roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

			_, err := roomUsecase.CreateSchedule(
				context.Background(),
				string(model.RoleAdmin),
				"00000000-0000-0000-0000-000000000010",
				[]int{1, 2},
				"09:00",
				"10:00",
			)
			if !errors.Is(err, tc.err) {
				t.Fatalf("expected %v, got %v", tc.err, err)
			}
		})
	}
}
