package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type slotsRepoStub struct {
	scheduleByRoomID    *model.Schedule
	scheduleByRoomIDErr error
	listSchedules       []model.Schedule
	listSchedulesErr    error

	listResponses []slotsListResult
	listCallCount int
	listRoomID    string
	listFrom      []time.Time
	listTo        []time.Time

	countResults []slotsCountResult
	countCallCnt int

	createSlotsCalls [][]model.Slot
	createSlotsErr   error

	lockTimeouts   []time.Duration
	lockTimeoutErr error
	locks          []time.Time
	lockErr        error

	withinTxCalls int
}

type slotsListResult struct {
	slots []model.Slot
	err   error
}

type slotsCountResult struct {
	count int
	err   error
}

func (s *slotsRepoStub) GetScheduleByRoomID(_ context.Context, _ string) (*model.Schedule, error) {
	if s.scheduleByRoomIDErr != nil {
		return nil, s.scheduleByRoomIDErr
	}

	return s.scheduleByRoomID, nil
}

func (s *slotsRepoStub) ListSchedules(_ context.Context) ([]model.Schedule, error) {
	if s.listSchedulesErr != nil {
		return nil, s.listSchedulesErr
	}

	return s.listSchedules, nil
}

func (s *slotsRepoStub) ListAvailableSlots(_ context.Context, roomID string, from, to time.Time) ([]model.Slot, error) {
	s.listRoomID = roomID
	s.listFrom = append(s.listFrom, from)
	s.listTo = append(s.listTo, to)

	index := s.listCallCount
	s.listCallCount++
	if index >= len(s.listResponses) {
		return nil, nil
	}

	result := s.listResponses[index]
	if result.err != nil {
		return nil, result.err
	}

	return result.slots, nil
}

func (s *slotsRepoStub) CountSlotsForDay(_ context.Context, _ string, _, _ time.Time) (int, error) {
	index := s.countCallCnt
	s.countCallCnt++
	if index >= len(s.countResults) {
		return 0, nil
	}

	result := s.countResults[index]
	return result.count, result.err
}

func (s *slotsRepoStub) CreateSlots(_ context.Context, slots []model.Slot) error {
	s.createSlotsCalls = append(s.createSlotsCalls, append([]model.Slot(nil), slots...))
	return s.createSlotsErr
}

func (s *slotsRepoStub) SetLockTimeout(_ context.Context, timeout time.Duration) error {
	s.lockTimeouts = append(s.lockTimeouts, timeout)
	return s.lockTimeoutErr
}

func (s *slotsRepoStub) LockSlotGeneration(_ context.Context, _ string, dayStart time.Time) error {
	s.locks = append(s.locks, dayStart)
	return s.lockErr
}

func (s *slotsRepoStub) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	s.withinTxCalls++
	return fn(ctx)
}

func newSlotsUsecaseForTests(repo *slotsRepoStub, now time.Time) RoomUsecase {
	return NewRoomUsecase(
		RoomDeps{
			ScheduleReader:   repo,
			SlotMaterializer: repo,
			SlotCounter:      repo,
			SlotLocker:       repo,
			SlotReader:       repo,
		},
		repo,
		fakeClock{now: now},
	)
}

func newSlotWarmupUsecaseForTests(repo *slotsRepoStub, now time.Time) SlotWarmupUsecase {
	roomUsecase := NewRoomUsecase(
		RoomDeps{
			ScheduleLister:   repo,
			SlotMaterializer: repo,
			SlotCounter:      repo,
			SlotLocker:       repo,
		},
		repo,
		fakeClock{now: now},
	)
	return roomUsecase.(SlotWarmupUsecase)
}

func TestRoomUsecaseListAvailableSlotsNoSchedule(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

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

	repo := &slotsRepoStub{scheduleByRoomIDErr: model.ErrRoomNotFound}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, model.ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsScheduleReadError(t *testing.T) {
	t.Parallel()

	readErr := errors.New("read schedule failed")
	repo := &slotsRepoStub{scheduleByRoomIDErr: readErr}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(
		context.Background(),
		"00000000-0000-0000-0000-000000000010",
		time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC),
	)
	if !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped schedule read error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsPastDate(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 24, 8, 0, 0, 0, time.UTC))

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

	if len(repo.createSlotsCalls) != 0 {
		t.Fatalf("expected no materialized slots, got %d", len(repo.createSlotsCalls))
	}
}

func TestRoomUsecaseListAvailableSlotsDayNotInSchedule(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{2},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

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

func TestRoomUsecaseListAvailableSlotsReturnsAvailableSlotsWithoutFallback(t *testing.T) {
	t.Parallel()

	slot := model.Slot{
		ID:         "00000000-0000-0000-0000-000000000030",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		ScheduleID: "00000000-0000-0000-0000-000000000020",
		Start:      time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
	}
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         slot.ScheduleID,
			RoomID:     slot.RoomID,
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: []model.Slot{slot}}},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), slot.RoomID, time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 || slots[0].ID != slot.ID {
		t.Fatalf("unexpected slots: %#v", slots)
	}

	if repo.countCallCnt != 0 {
		t.Fatalf("expected no count fallback, got %d", repo.countCallCnt)
	}
	if repo.withinTxCalls != 0 {
		t.Fatalf("expected no tx fallback, got %d", repo.withinTxCalls)
	}
}

func TestRoomUsecaseListAvailableSlotsFirstReadError(t *testing.T) {
	t.Parallel()

	readErr := errors.New("list available slots failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{err: readErr}},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, readErr) {
		t.Fatalf("expected wrapped first list error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsReturnsEmptyWhenDayIsAlreadyMaterialized(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: nil}},
		countResults:  []slotsCountResult{{count: 2}},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 0 {
		t.Fatalf("expected empty slots, got %#v", slots)
	}
	if repo.withinTxCalls != 0 {
		t.Fatalf("expected no tx fallback, got %d", repo.withinTxCalls)
	}
}

func TestRoomUsecaseListAvailableSlotsMaterializesMissingDay(t *testing.T) {
	t.Parallel()

	slot := model.Slot{
		ID:         "00000000-0000-0000-0000-000000000031",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		ScheduleID: "00000000-0000-0000-0000-000000000020",
		Start:      time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
	}
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         slot.ScheduleID,
			RoomID:     slot.RoomID,
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{
			{slots: nil},
			{slots: []model.Slot{slot}},
		},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
		},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), slot.RoomID, time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 || slots[0].ID != slot.ID {
		t.Fatalf("unexpected slots: %#v", slots)
	}
	if repo.withinTxCalls != 1 {
		t.Fatalf("expected one tx fallback, got %d", repo.withinTxCalls)
	}
	if len(repo.createSlotsCalls) != 1 {
		t.Fatalf("expected one create slots call, got %d", len(repo.createSlotsCalls))
	}
	if len(repo.lockTimeouts) != 1 || repo.lockTimeouts[0] != slotGenerationLockTimeout {
		t.Fatalf("unexpected lock timeouts: %#v", repo.lockTimeouts)
	}
	if len(repo.locks) != 1 || !repo.locks[0].Equal(time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected locks: %#v", repo.locks)
	}
}

func TestRoomUsecaseListAvailableSlotsSkipsCreateWhenDayMaterializedInsideTx(t *testing.T) {
	t.Parallel()

	slot := model.Slot{
		ID:         "00000000-0000-0000-0000-000000000034",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		ScheduleID: "00000000-0000-0000-0000-000000000020",
		Start:      time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
	}
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         slot.ScheduleID,
			RoomID:     slot.RoomID,
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{
			{slots: nil},
			{slots: []model.Slot{slot}},
		},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 2},
		},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), slot.RoomID, time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 || slots[0].ID != slot.ID {
		t.Fatalf("unexpected slots: %#v", slots)
	}
	if len(repo.createSlotsCalls) != 0 {
		t.Fatalf("expected no create slots call, got %d", len(repo.createSlotsCalls))
	}
}

func TestRoomUsecaseListAvailableSlotsCountError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("count slots failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: nil}},
		countResults:  []slotsCountResult{{err: repoErr}},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped count error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsSetLockTimeoutError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("set lock timeout failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses:  []slotsListResult{{slots: nil}},
		countResults:   []slotsCountResult{{count: 0}},
		lockTimeoutErr: repoErr,
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped set lock timeout error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsLockError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("lock failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: nil}},
		countResults: []slotsCountResult{
			{count: 0},
		},
		lockErr: repoErr,
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped lock error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsRecoversAfterLockTimeout(t *testing.T) {
	t.Parallel()

	slot := model.Slot{
		ID:         "00000000-0000-0000-0000-000000000033",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		ScheduleID: "00000000-0000-0000-0000-000000000020",
		Start:      time.Date(2026, time.March, 23, 9, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 23, 9, 30, 0, 0, time.UTC),
	}
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         slot.ScheduleID,
			RoomID:     slot.RoomID,
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{
			{slots: nil},
			{slots: []model.Slot{slot}},
		},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
			{count: 2},
		},
		lockErr: model.ErrSlotGenerationTimeout,
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), slot.RoomID, time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 || slots[0].ID != slot.ID {
		t.Fatalf("unexpected slots: %#v", slots)
	}
	if repo.countCallCnt != 3 {
		t.Fatalf("expected retry count after timeout, got %d", repo.countCallCnt)
	}
}

func TestRoomUsecaseListAvailableSlotsReturnsTimeoutWhenDayStillMissingAfterLockTimeout(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: nil}},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
			{count: 0},
			{count: 0},
		},
		lockErr: model.ErrSlotGenerationTimeout,
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, model.ErrSlotGenerationTimeout) {
		t.Fatalf("expected ErrSlotGenerationTimeout, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsCreateSlotsError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("create slots failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{{slots: nil}},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
		},
		createSlotsErr: repoErr,
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped create slots error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsSecondReadError(t *testing.T) {
	t.Parallel()

	repoErr := errors.New("second list failed")
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         "00000000-0000-0000-0000-000000000020",
			RoomID:     "00000000-0000-0000-0000-000000000010",
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "10:00",
		},
		listResponses: []slotsListResult{
			{slots: nil},
			{err: repoErr},
		},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
		},
	}
	roomUsecase := newSlotsUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	_, err := roomUsecase.ListAvailableSlots(context.Background(), "00000000-0000-0000-0000-000000000010", time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected wrapped second read error, got %v", err)
	}
}

func TestRoomUsecaseListAvailableSlotsFiltersPastSlotsForCurrentDay(t *testing.T) {
	t.Parallel()

	slot := model.Slot{
		ID:         "00000000-0000-0000-0000-000000000032",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		ScheduleID: "00000000-0000-0000-0000-000000000020",
		Start:      time.Date(2026, time.March, 23, 10, 0, 0, 0, time.UTC),
		End:        time.Date(2026, time.March, 23, 10, 30, 0, 0, time.UTC),
	}
	repo := &slotsRepoStub{
		scheduleByRoomID: &model.Schedule{
			ID:         slot.ScheduleID,
			RoomID:     slot.RoomID,
			DaysOfWeek: []int{1},
			StartTime:  "09:00",
			EndTime:    "11:00",
		},
		listResponses: []slotsListResult{{slots: []model.Slot{slot}}},
	}
	now := time.Date(2026, time.March, 23, 9, 45, 0, 0, time.UTC)
	roomUsecase := newSlotsUsecaseForTests(repo, now)

	slots, err := roomUsecase.ListAvailableSlots(context.Background(), slot.RoomID, time.Date(2026, time.March, 23, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("ListAvailableSlots returned error: %v", err)
	}

	if len(slots) != 1 {
		t.Fatalf("unexpected slots: %#v", slots)
	}
	if len(repo.listFrom) != 1 || !repo.listFrom[0].Equal(now) {
		t.Fatalf("expected list from %v, got %#v", now, repo.listFrom)
	}
	if len(repo.listTo) != 1 || !repo.listTo[0].Equal(time.Date(2026, time.March, 24, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected list to %#v", repo.listTo)
	}
}

func TestExpectedSlotsCountInvalidPersistedSchedule(t *testing.T) {
	t.Parallel()

	_, err := expectedSlotsCount(model.Schedule{
		ID:         "00000000-0000-0000-0000-000000000020",
		RoomID:     "00000000-0000-0000-0000-000000000010",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:15",
	})
	if !errors.Is(err, ErrInvalidSchedule) {
		t.Fatalf("expected ErrInvalidSchedule, got %v", err)
	}
}

func TestSlotWarmupUsecaseSuccess(t *testing.T) {
	t.Parallel()

	repo := &slotsRepoStub{
		listSchedules: []model.Schedule{
			{
				ID:         "00000000-0000-0000-0000-000000000020",
				RoomID:     "00000000-0000-0000-0000-000000000010",
				DaysOfWeek: []int{1, 3},
				StartTime:  "09:00",
				EndTime:    "10:00",
			},
			{
				ID:         "00000000-0000-0000-0000-000000000021",
				RoomID:     "00000000-0000-0000-0000-000000000011",
				DaysOfWeek: []int{2},
				StartTime:  "11:00",
				EndTime:    "12:00",
			},
		},
		countResults: []slotsCountResult{
			{count: 0},
			{count: 0},
			{count: 0},
		},
	}
	warmupUsecase := newSlotWarmupUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	if err := warmupUsecase.WarmupFutureSlots(context.Background()); err != nil {
		t.Fatalf("WarmupFutureSlots returned error: %v", err)
	}

	if repo.withinTxCalls != 3 {
		t.Fatalf("expected 3 transactions, got %d", repo.withinTxCalls)
	}
	if len(repo.createSlotsCalls) != 3 {
		t.Fatalf("expected 3 create slots calls, got %d", len(repo.createSlotsCalls))
	}
}

func TestSlotWarmupUsecaseListSchedulesError(t *testing.T) {
	t.Parallel()

	listErr := errors.New("list schedules failed")
	repo := &slotsRepoStub{listSchedulesErr: listErr}
	warmupUsecase := newSlotWarmupUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	err := warmupUsecase.WarmupFutureSlots(context.Background())
	if !errors.Is(err, listErr) {
		t.Fatalf("expected wrapped list schedules error, got %v", err)
	}
}

func TestSlotWarmupUsecaseMaterializationError(t *testing.T) {
	t.Parallel()

	createErr := errors.New("create slots failed")
	repo := &slotsRepoStub{
		listSchedules: []model.Schedule{
			{
				ID:         "00000000-0000-0000-0000-000000000020",
				RoomID:     "00000000-0000-0000-0000-000000000010",
				DaysOfWeek: []int{1},
				StartTime:  "09:00",
				EndTime:    "10:00",
			},
		},
		countResults:   []slotsCountResult{{count: 0}},
		createSlotsErr: createErr,
	}
	warmupUsecase := newSlotWarmupUsecaseForTests(repo, time.Date(2026, time.March, 23, 8, 0, 0, 0, time.UTC))

	err := warmupUsecase.WarmupFutureSlots(context.Background())
	if !errors.Is(err, createErr) {
		t.Fatalf("expected wrapped materialization error, got %v", err)
	}
}
