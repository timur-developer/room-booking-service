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

type ScheduleCreator interface {
	CreateSchedule(ctx context.Context, schedule model.Schedule) (model.Schedule, error)
}

type ScheduleReader interface {
	GetScheduleByRoomID(ctx context.Context, roomID string) (*model.Schedule, error)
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

	_, _, normalizedStartTime, normalizedEndTime, err := parseScheduleWindow(startTime, endTime)
	if err != nil {
		return model.Schedule{}, ErrInvalidSchedule
	}

	schedule := model.Schedule{
		ID:         uuid.NewString(),
		RoomID:     roomID,
		DaysOfWeek: normalizedDays,
		StartTime:  normalizedStartTime,
		EndTime:    normalizedEndTime,
	}

	if u.txManager == nil {
		return model.Schedule{}, fmt.Errorf("create schedule: transaction manager is not configured")
	}

	var createdSchedule model.Schedule
	today := startOfUTCDay(u.clock.Now().UTC())

	err = u.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		createdSchedule, err = u.scheduleCreator.CreateSchedule(txCtx, schedule)
		if err != nil {
			if errors.Is(err, model.ErrRoomNotFound) || errors.Is(err, model.ErrScheduleExists) {
				return err
			}

			return fmt.Errorf("create schedule: %w", err)
		}

		for _, dayStart := range warmupDays(today, slotWarmupDays) {
			if !scheduleMatchesDate(schedule, dayStart) {
				continue
			}

			if err := u.ensureSlotsForDayTx(txCtx, createdSchedule, dayStart); err != nil {
				return fmt.Errorf("warmup schedule slots: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, model.ErrRoomNotFound) || errors.Is(err, model.ErrScheduleExists) {
			return model.Schedule{}, err
		}

		return model.Schedule{}, err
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

func parseScheduleWindow(startTime, endTime string) (int, int, string, string, error) {
	startMinutes, normalizedStartTime, err := parseTimeOfDay(startTime)
	if err != nil {
		return 0, 0, "", "", ErrInvalidSchedule
	}

	endMinutes, normalizedEndTime, err := parseTimeOfDay(endTime)
	if err != nil {
		return 0, 0, "", "", ErrInvalidSchedule
	}

	if startMinutes >= endMinutes {
		return 0, 0, "", "", ErrInvalidSchedule
	}

	if (endMinutes-startMinutes)%30 != 0 {
		return 0, 0, "", "", ErrInvalidSchedule
	}

	return startMinutes, endMinutes, normalizedStartTime, normalizedEndTime, nil
}
