package usecase

import (
	"context"
	"errors"
	"time"

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/platform/clock"
)

var (
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidSchedule = errors.New("invalid schedule")
)

type RoomUsecase interface {
	CreateRoom(ctx context.Context, role, name string, description *string, capacity *int) (model.Room, error)
	ListRooms(ctx context.Context) ([]model.Room, error)
	CreateSchedule(ctx context.Context, role, roomID string, daysOfWeek []int, startTime, endTime string) (model.Schedule, error)
	ListAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error)
}

type roomUsecase struct {
	roomCreator      RoomCreator
	roomReader       RoomReader
	scheduleCreator  ScheduleCreator
	scheduleReader   ScheduleReader
	scheduleLister   ScheduleLister
	slotMaterializer SlotMaterializer
	slotCounter      SlotCounter
	slotLocker       SlotGenerationLocker
	slotReader       SlotReader
	txManager        TxManager
	clock            clock.Clock
}

func NewRoomUsecase(
	roomCreator RoomCreator,
	roomReader RoomReader,
	scheduleCreator ScheduleCreator,
	scheduleReader ScheduleReader,
	scheduleLister ScheduleLister,
	slotMaterializer SlotMaterializer,
	slotCounter SlotCounter,
	slotLocker SlotGenerationLocker,
	slotReader SlotReader,
	txManager TxManager,
	clock clock.Clock,
) RoomUsecase {
	return &roomUsecase{
		roomCreator:      roomCreator,
		roomReader:       roomReader,
		scheduleCreator:  scheduleCreator,
		scheduleReader:   scheduleReader,
		scheduleLister:   scheduleLister,
		slotMaterializer: slotMaterializer,
		slotCounter:      slotCounter,
		slotLocker:       slotLocker,
		slotReader:       slotReader,
		txManager:        txManager,
		clock:            clock,
	}
}
