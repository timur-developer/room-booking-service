package usecase

import (
	"context"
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
	scheduleByRoomID     *model.Schedule
	scheduleByRoomIDErr  error
	scheduleLookupRoomID string
	createSlots          []model.Slot
	createSlotsErr       error
	listSlots            []model.Slot
	listSlotsErr         error
	listSlotsRoomID      string
	listSlotsFrom        time.Time
	listSlotsTo          time.Time
}

type fakeClock struct {
	now time.Time
}

func (c fakeClock) Now() time.Time {
	return c.now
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

func (s *stubRoomRepository) GetScheduleByRoomID(_ context.Context, roomID string) (*model.Schedule, error) {
	s.scheduleLookupRoomID = roomID

	if s.scheduleByRoomIDErr != nil {
		return nil, s.scheduleByRoomIDErr
	}

	return s.scheduleByRoomID, nil
}

func (s *stubRoomRepository) CreateSlots(_ context.Context, slots []model.Slot) error {
	s.createSlots = append([]model.Slot(nil), slots...)

	return s.createSlotsErr
}

func (s *stubRoomRepository) ListAvailableSlots(_ context.Context, roomID string, from, to time.Time) ([]model.Slot, error) {
	s.listSlotsRoomID = roomID
	s.listSlotsFrom = from
	s.listSlotsTo = to

	if s.listSlotsErr != nil {
		return nil, s.listSlotsErr
	}

	return s.listSlots, nil
}

func newRoomUsecaseForTests(repo *stubRoomRepository, now time.Time) RoomUsecase {
	return NewRoomUsecase(
		RoomDeps{
			RoomCreator:      repo,
			RoomReader:       repo,
			ScheduleCreator:  repo,
			ScheduleReader:   repo,
			SlotMaterializer: repo,
			SlotReader:       repo,
		},
		nil,
		fakeClock{now: now},
	)
}
