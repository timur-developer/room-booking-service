package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type scheduleRepoStub struct {
	createSchedule       model.Schedule
	createScheduleErr    error
	createScheduleResult model.Schedule
	hasScheduleResult    bool

	createSlotsCalls [][]model.Slot
	createSlotsErr   error

	countResults []slotsCountResult
	countCallCnt int

	lockTimeouts   []time.Duration
	lockTimeoutErr error
	locks          []time.Time
	lockErr        error

	withinTxCalls int
}

func (s *scheduleRepoStub) CreateSchedule(_ context.Context, schedule model.Schedule) (model.Schedule, error) {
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

func (s *scheduleRepoStub) CreateSlots(_ context.Context, slots []model.Slot) error {
	s.createSlotsCalls = append(s.createSlotsCalls, append([]model.Slot(nil), slots...))
	return s.createSlotsErr
}

func (s *scheduleRepoStub) CountSlotsForDay(_ context.Context, _ string, _, _ time.Time) (int, error) {
	index := s.countCallCnt
	s.countCallCnt++
	if index >= len(s.countResults) {
		return 0, nil
	}

	result := s.countResults[index]
	return result.count, result.err
}

func (s *scheduleRepoStub) SetLockTimeout(_ context.Context, timeout time.Duration) error {
	s.lockTimeouts = append(s.lockTimeouts, timeout)
	return s.lockTimeoutErr
}

func (s *scheduleRepoStub) LockSlotGeneration(_ context.Context, _ string, dayStart time.Time) error {
	s.locks = append(s.locks, dayStart)
	return s.lockErr
}

func (s *scheduleRepoStub) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	s.withinTxCalls++
	return fn(ctx)
}

func newScheduleUsecaseForTests(repo *scheduleRepoStub, now time.Time) RoomUsecase {
	return NewRoomUsecase(
		RoomDeps{
			ScheduleCreator:  repo,
			SlotMaterializer: repo,
			SlotCounter:      repo,
			SlotLocker:       repo,
		},
		repo,
		fakeClock{now: now},
	)
}

func TestRoomUsecaseCreateScheduleSuccess(t *testing.T) {
	t.Parallel()

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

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
	if repo.withinTxCalls != 1 {
		t.Fatalf("expected one transaction, got %d", repo.withinTxCalls)
	}
	if len(repo.createSlotsCalls) != 3 {
		t.Fatalf("expected warmup for matching days only, got %d calls", len(repo.createSlotsCalls))
	}
	if !repo.createSlotsCalls[0][0].Start.Equal(time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected first warmup start: %v", repo.createSlotsCalls[0][0].Start)
	}
	if !repo.createSlotsCalls[1][0].Start.Equal(time.Date(2026, time.March, 25, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected second warmup start: %v", repo.createSlotsCalls[1][0].Start)
	}
	if !repo.createSlotsCalls[2][0].Start.Equal(time.Date(2026, time.March, 27, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected third warmup start: %v", repo.createSlotsCalls[2][0].Start)
	}
}

func TestRoomUsecaseCreateScheduleForbidden(t *testing.T) {
	t.Parallel()

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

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

func TestRoomUsecaseCreateScheduleBlankRoomID(t *testing.T) {
	t.Parallel()

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.CreateSchedule(
		context.Background(),
		string(model.RoleAdmin),
		"   ",
		[]int{1, 2},
		"09:00",
		"10:00",
	)
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestRoomUsecaseCreateScheduleInvalidDays(t *testing.T) {
	t.Parallel()

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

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

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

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

func TestRoomUsecaseCreateScheduleMalformedTime(t *testing.T) {
	t.Parallel()

	repo := &scheduleRepoStub{}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

	testCases := []struct {
		name      string
		startTime string
		endTime   string
	}{
		{name: "bad_start_format", startTime: "bad", endTime: "10:00"},
		{name: "bad_end_format", startTime: "09:00", endTime: "bad"},
		{name: "hour_out_of_range", startTime: "24:00", endTime: "10:00"},
		{name: "minute_out_of_range", startTime: "09:60", endTime: "10:00"},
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

			repo := &scheduleRepoStub{createScheduleErr: tc.err}
			roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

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

func TestRoomUsecaseCreateScheduleGenericRepositoryError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("insert failed")
	repo := &scheduleRepoStub{createScheduleErr: repoErr}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.CreateSchedule(
		context.Background(),
		string(model.RoleAdmin),
		" 00000000-0000-0000-0000-000000000010 ",
		[]int{1, 2},
		"09:00",
		"10:00",
	)
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped repository error, got %v", err)
	}

	if repo.createSchedule.RoomID != "00000000-0000-0000-0000-000000000010" {
		t.Fatalf("expected trimmed room id, got %q", repo.createSchedule.RoomID)
	}
}

func TestRoomUsecaseCreateScheduleWarmupError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("lock failed")
	repo := &scheduleRepoStub{lockErr: repoErr}
	roomUsecase := newScheduleUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.CreateSchedule(
		context.Background(),
		string(model.RoleAdmin),
		"00000000-0000-0000-0000-000000000010",
		[]int{1},
		"09:00",
		"10:00",
	)
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped warmup error, got %v", err)
	}
	if repo.withinTxCalls != 1 {
		t.Fatalf("expected one transaction, got %d", repo.withinTxCalls)
	}
}
