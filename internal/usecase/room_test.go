package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type stubRoomRepository struct {
	createRoom           model.Room
	createErr            error
	listRooms            []model.Room
	listErr              error
	createSchedule       model.Schedule
	createScheduleErr    error
	createScheduleResult model.Schedule
	hasScheduleResult    bool
}

func (s *stubRoomRepository) Create(_ context.Context, room model.Room) (model.Room, error) {
	if s.createErr != nil {
		return model.Room{}, s.createErr
	}

	room.CreatedAt = time.Date(2026, time.March, 21, 12, 0, 0, 0, time.UTC)
	s.createRoom = room

	return room, nil
}

func (s *stubRoomRepository) List(_ context.Context) ([]model.Room, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}

	return s.listRooms, nil
}

func (s *stubRoomRepository) CreateSchedule(_ context.Context, schedule model.Schedule) (model.Schedule, error) {
	s.createSchedule = schedule

	if s.createScheduleErr != nil {
		return model.Schedule{}, s.createScheduleErr
	}

	if s.hasScheduleResult {
		return s.createScheduleResult, nil
	}

	schedule.CreatedAt = time.Date(2026, time.March, 21, 12, 0, 0, 0, time.UTC)

	return schedule, nil
}

func TestRoomUsecaseCreateRoomSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := NewRoomUsecase(repo, repo, repo)
	description := "Quiet room"
	capacity := 6

	room, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleAdmin), "  Focus Room  ", &description, &capacity)
	if err != nil {
		t.Fatalf("CreateRoom returned error: %v", err)
	}

	if room.ID == "" {
		t.Fatal("expected room id to be generated")
	}

	if room.Name != "Focus Room" {
		t.Fatalf("expected trimmed name, got %q", room.Name)
	}

	if repo.createRoom.Name != "Focus Room" {
		t.Fatalf("expected repository to receive trimmed name, got %q", repo.createRoom.Name)
	}
}

func TestRoomUsecaseCreateRoomForbidden(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := NewRoomUsecase(repo, repo, repo)

	_, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleUser), "Room", nil, nil)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestRoomUsecaseListRoomsSuccessForUser(t *testing.T) {
	t.Parallel()

	expectedRooms := []model.Room{{ID: "room-1", Name: "Room 1"}}
	repo := &stubRoomRepository{listRooms: expectedRooms}
	roomUsecase := NewRoomUsecase(repo, repo, repo)

	rooms, err := roomUsecase.ListRooms(context.Background())
	if err != nil {
		t.Fatalf("ListRooms returned error: %v", err)
	}

	if len(rooms) != 1 || rooms[0].ID != "room-1" {
		t.Fatalf("unexpected rooms: %#v", rooms)
	}
}

func TestRoomUsecaseCreateScheduleSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := NewRoomUsecase(repo, repo, repo)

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
	roomUsecase := NewRoomUsecase(repo, repo, repo)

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
	roomUsecase := NewRoomUsecase(repo, repo, repo)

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
	roomUsecase := NewRoomUsecase(repo, repo, repo)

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
			roomUsecase := NewRoomUsecase(repo, repo, repo)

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
