package usecase

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"test-backend-1-timur-developer/internal/model"

	"github.com/google/uuid"
)

var (
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidSchedule = errors.New("invalid schedule")
)

type RoomCreator interface {
	Create(ctx context.Context, room model.Room) (model.Room, error)
}

type RoomReader interface {
	List(ctx context.Context) ([]model.Room, error)
}

type ScheduleCreator interface {
	CreateSchedule(ctx context.Context, schedule model.Schedule) (model.Schedule, error)
}

type RoomUsecase interface {
	CreateRoom(ctx context.Context, role, name string, description *string, capacity *int) (model.Room, error)
	ListRooms(ctx context.Context) ([]model.Room, error)
	CreateSchedule(ctx context.Context, role, roomID string, daysOfWeek []int, startTime, endTime string) (model.Schedule, error)
}

type roomUsecase struct {
	roomCreator     RoomCreator
	roomReader      RoomReader
	scheduleCreator ScheduleCreator
}

func NewRoomUsecase(roomCreator RoomCreator, roomReader RoomReader, scheduleCreator ScheduleCreator) RoomUsecase {
	return &roomUsecase{
		roomCreator:     roomCreator,
		roomReader:      roomReader,
		scheduleCreator: scheduleCreator,
	}
}

func (u *roomUsecase) CreateRoom(ctx context.Context, role, name string, description *string, capacity *int) (model.Room, error) {
	if model.Role(role) != model.RoleAdmin {
		return model.Room{}, ErrForbidden
	}

	room := model.Room{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(name),
		Description: description,
		Capacity:    capacity,
	}

	createdRoom, err := u.roomCreator.Create(ctx, room)
	if err != nil {
		return model.Room{}, fmt.Errorf("create room: %w", err)
	}

	return createdRoom, nil
}

func (u *roomUsecase) ListRooms(ctx context.Context) ([]model.Room, error) {
	rooms, err := u.roomReader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	return rooms, nil
}

func (u *roomUsecase) CreateSchedule(ctx context.Context, role, roomID string, daysOfWeek []int, startTime, endTime string) (model.Schedule, error) {
	if model.Role(role) != model.RoleAdmin {
		return model.Schedule{}, ErrForbidden
	}

	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		return model.Schedule{}, ErrInvalidSchedule
	}

	normalizedDays, err := normalizeDaysOfWeek(daysOfWeek)
	if err != nil {
		return model.Schedule{}, err
	}

	startMinutes, normalizedStartTime, err := parseTimeOfDay(startTime)
	if err != nil {
		return model.Schedule{}, err
	}

	endMinutes, normalizedEndTime, err := parseTimeOfDay(endTime)
	if err != nil {
		return model.Schedule{}, err
	}

	if startMinutes >= endMinutes {
		return model.Schedule{}, ErrInvalidSchedule
	}

	if (endMinutes-startMinutes)%30 != 0 {
		return model.Schedule{}, ErrInvalidSchedule
	}

	schedule := model.Schedule{
		ID:         uuid.NewString(),
		RoomID:     roomID,
		DaysOfWeek: normalizedDays,
		StartTime:  normalizedStartTime,
		EndTime:    normalizedEndTime,
	}

	createdSchedule, err := u.scheduleCreator.CreateSchedule(ctx, schedule)
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) || errors.Is(err, model.ErrScheduleExists) {
			return model.Schedule{}, err
		}

		return model.Schedule{}, fmt.Errorf("create schedule: %w", err)
	}

	return createdSchedule, nil
}

func normalizeDaysOfWeek(daysOfWeek []int) ([]int, error) {
	if len(daysOfWeek) == 0 {
		return nil, ErrInvalidSchedule
	}

	normalized := make([]int, 0, len(daysOfWeek))
	seen := make(map[int]struct{}, len(daysOfWeek))

	for _, day := range daysOfWeek {
		if day < 1 || day > 7 {
			return nil, ErrInvalidSchedule
		}

		if _, ok := seen[day]; ok {
			return nil, ErrInvalidSchedule
		}

		seen[day] = struct{}{}
		normalized = append(normalized, day)
	}

	sort.Ints(normalized)

	return normalized, nil
}

func parseTimeOfDay(value string) (int, string, error) {
	parts := strings.Split(strings.TrimSpace(value), ":")
	if len(parts) != 2 {
		return 0, "", ErrInvalidSchedule
	}

	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", ErrInvalidSchedule
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, "", ErrInvalidSchedule
	}

	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return 0, "", ErrInvalidSchedule
	}

	return hour*60 + minute, fmt.Sprintf("%02d:%02d", hour, minute), nil
}
