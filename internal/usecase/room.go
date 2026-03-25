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

type RoomDeps struct {
	RoomCreator      RoomCreator
	RoomReader       RoomReader
	ScheduleCreator  ScheduleCreator
	ScheduleReader   ScheduleReader
	ScheduleLister   ScheduleLister
	SlotMaterializer SlotMaterializer
	SlotCounter      SlotCounter
	SlotLocker       SlotGenerationLocker
	SlotReader       SlotReader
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

func NewRoomUsecase(deps RoomDeps, txManager TxManager, clk clock.Clock) RoomUsecase {
	return &roomUsecase{
		roomCreator:      deps.RoomCreator,
		roomReader:       deps.RoomReader,
		scheduleCreator:  deps.ScheduleCreator,
		scheduleReader:   deps.ScheduleReader,
		scheduleLister:   deps.ScheduleLister,
		slotMaterializer: deps.SlotMaterializer,
		slotCounter:      deps.SlotCounter,
		slotLocker:       deps.SlotLocker,
		slotReader:       deps.SlotReader,
		txManager:        txManager,
		clock:            clk,
	}
}
