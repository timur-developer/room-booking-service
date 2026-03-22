package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/model"

	"github.com/google/uuid"
)

type SlotMaterializer interface {
	CreateSlots(ctx context.Context, slots []model.Slot) error
}

type SlotReader interface {
	ListAvailableSlots(ctx context.Context, roomID string, from, to time.Time) ([]model.Slot, error)
}

func (u *roomUsecase) ListAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]model.Slot, error) {
	schedule, err := u.scheduleReader.GetScheduleByRoomID(ctx, strings.TrimSpace(roomID))
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) {
			return nil, err
		}

		return nil, fmt.Errorf("get schedule by room id: %w", err)
	}

	if schedule == nil {
		return []model.Slot{}, nil
	}

	dayStart := startOfUTCDay(date)
	now := u.clock.Now().UTC()

	if dayStart.Before(startOfUTCDay(now)) {
		return []model.Slot{}, nil
	}

	if !scheduleMatchesDate(*schedule, dayStart) {
		return []model.Slot{}, nil
	}

	slots, err := buildSlots(*schedule, dayStart)
	if err != nil {
		return nil, fmt.Errorf("build slots: %w", err)
	}

	if len(slots) > 0 {
		if err := u.slotMaterializer.CreateSlots(ctx, slots); err != nil {
			return nil, fmt.Errorf("create slots: %w", err)
		}
	}

	from := dayStart
	if sameUTCDay(dayStart, now) && now.After(from) {
		from = now
	}

	availableSlots, err := u.slotReader.ListAvailableSlots(ctx, schedule.RoomID, from, dayStart.Add(24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}

	return availableSlots, nil
}

func buildSlots(schedule model.Schedule, dayStart time.Time) ([]model.Slot, error) {
	startMinutes, endMinutes, _, _, err := parseScheduleWindow(schedule.StartTime, schedule.EndTime)
	if err != nil {
		return nil, ErrInvalidSchedule
	}

	startAt := dayStart.Add(time.Duration(startMinutes) * time.Minute)
	endAt := dayStart.Add(time.Duration(endMinutes) * time.Minute)
	slots := make([]model.Slot, 0, (endMinutes-startMinutes)/30)

	for slotStart := startAt; slotStart.Before(endAt); slotStart = slotStart.Add(30 * time.Minute) {
		slotEnd := slotStart.Add(30 * time.Minute)
		if slotEnd.After(endAt) {
			break
		}

		slots = append(slots, model.Slot{
			ID:         uuid.NewString(),
			RoomID:     schedule.RoomID,
			ScheduleID: schedule.ID,
			Start:      slotStart,
			End:        slotEnd,
		})
	}

	return slots, nil
}

func scheduleMatchesDate(schedule model.Schedule, date time.Time) bool {
	targetDay := weekdayToAPIDay(date.Weekday())

	for _, day := range schedule.DaysOfWeek {
		if day == targetDay {
			return true
		}
	}

	return false
}

func weekdayToAPIDay(day time.Weekday) int {
	if day == time.Sunday {
		return 7
	}

	return int(day)
}

func startOfUTCDay(value time.Time) time.Time {
	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func sameUTCDay(left, right time.Time) bool {
	left = left.UTC()
	right = right.UTC()

	return left.Year() == right.Year() && left.YearDay() == right.YearDay()
}
