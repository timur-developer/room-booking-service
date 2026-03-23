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

const (
	slotDuration              = 30 * time.Minute
	slotWarmupDays            = 7
	slotGenerationLockTimeout = 100 * time.Millisecond
	slotGenerationRetryDelay  = 25 * time.Millisecond
	slotGenerationRetryCount  = 3
)

type SlotWarmupUsecase interface {
	WarmupFutureSlots(ctx context.Context) error
}

type SlotMaterializer interface {
	CreateSlots(ctx context.Context, slots []model.Slot) error
}

type SlotCounter interface {
	CountSlotsForDay(ctx context.Context, roomID string, from, to time.Time) (int, error)
}

type SlotGenerationLocker interface {
	SetLockTimeout(ctx context.Context, timeout time.Duration) error
	LockSlotGeneration(ctx context.Context, roomID string, dayStart time.Time) error
}

type SlotReader interface {
	ListAvailableSlots(ctx context.Context, roomID string, from, to time.Time) ([]model.Slot, error)
}

type ScheduleLister interface {
	ListSchedules(ctx context.Context) ([]model.Schedule, error)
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

	expectedCount, err := expectedSlotsCount(*schedule)
	if err != nil {
		return nil, fmt.Errorf("expected slots count: %w", err)
	}

	from := dayStart
	if sameUTCDay(dayStart, now) && now.After(from) {
		from = now
	}

	availableSlots, err := u.slotReader.ListAvailableSlots(ctx, schedule.RoomID, from, dayStart.Add(24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}

	if len(availableSlots) > 0 {
		return availableSlots, nil
	}

	if u.slotCounter == nil {
		return nil, fmt.Errorf("count slots for day: slot counter is not configured")
	}

	actualCount, err := u.slotCounter.CountSlotsForDay(ctx, schedule.RoomID, dayStart, dayStart.Add(24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("count slots for day: %w", err)
	}

	if actualCount >= expectedCount {
		return []model.Slot{}, nil
	}

	if err := u.ensureSlotsForDay(ctx, *schedule, dayStart); err != nil {
		if errors.Is(err, model.ErrSlotGenerationTimeout) {
			return u.listAvailableSlotsAfterTimeout(ctx, *schedule, from, dayStart, expectedCount)
		}

		return nil, err
	}

	availableSlots, err = u.slotReader.ListAvailableSlots(ctx, schedule.RoomID, from, dayStart.Add(24*time.Hour))
	if err != nil {
		return nil, fmt.Errorf("list available slots after ensure: %w", err)
	}

	return availableSlots, nil
}

func (u *roomUsecase) listAvailableSlotsAfterTimeout(
	ctx context.Context,
	schedule model.Schedule,
	from time.Time,
	dayStart time.Time,
	expectedCount int,
) ([]model.Slot, error) {
	for attempt := 0; attempt < slotGenerationRetryCount; attempt++ {
		actualCount, err := u.slotCounter.CountSlotsForDay(ctx, schedule.RoomID, dayStart, dayStart.Add(24*time.Hour))
		if err != nil {
			return nil, fmt.Errorf("count slots after timeout: %w", err)
		}

		if actualCount >= expectedCount {
			availableSlots, err := u.slotReader.ListAvailableSlots(ctx, schedule.RoomID, from, dayStart.Add(24*time.Hour))
			if err != nil {
				return nil, fmt.Errorf("list available slots after timeout: %w", err)
			}

			return availableSlots, nil
		}

		if attempt == slotGenerationRetryCount-1 {
			break
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(slotGenerationRetryDelay):
		}
	}

	return nil, model.ErrSlotGenerationTimeout
}

func (u *roomUsecase) WarmupFutureSlots(ctx context.Context) error {
	if u.scheduleLister == nil {
		return fmt.Errorf("list schedules: schedule lister is not configured")
	}

	schedules, err := u.scheduleLister.ListSchedules(ctx)
	if err != nil {
		return fmt.Errorf("list schedules: %w", err)
	}

	today := startOfUTCDay(u.clock.Now().UTC())
	for _, schedule := range schedules {
		for _, dayStart := range warmupDays(today, slotWarmupDays) {
			if !scheduleMatchesDate(schedule, dayStart) {
				continue
			}

			if err := u.ensureSlotsForDay(ctx, schedule, dayStart); err != nil {
				return fmt.Errorf("ensure slots for room %s on %s: %w", schedule.RoomID, dayStart.Format(time.DateOnly), err)
			}
		}
	}

	return nil
}

func (u *roomUsecase) ensureSlotsForDay(ctx context.Context, schedule model.Schedule, dayStart time.Time) error {
	if u.txManager == nil {
		return fmt.Errorf("ensure slots for day: transaction manager is not configured")
	}

	return u.txManager.WithinTx(ctx, func(txCtx context.Context) error {
		if err := u.ensureSlotsForDayTx(txCtx, schedule, dayStart); err != nil {
			return err
		}

		return nil
	})
}

func (u *roomUsecase) ensureSlotsForDayTx(ctx context.Context, schedule model.Schedule, dayStart time.Time) error {
	if u.slotCounter == nil {
		return fmt.Errorf("count slots for day: slot counter is not configured")
	}
	if u.slotLocker == nil {
		return fmt.Errorf("lock slot generation: slot locker is not configured")
	}

	expectedCount, err := expectedSlotsCount(schedule)
	if err != nil {
		return fmt.Errorf("expected slots count: %w", err)
	}
	if expectedCount == 0 {
		return nil
	}

	if err := u.slotLocker.SetLockTimeout(ctx, slotGenerationLockTimeout); err != nil {
		return fmt.Errorf("set lock timeout: %w", err)
	}

	if err := u.slotLocker.LockSlotGeneration(ctx, schedule.RoomID, dayStart); err != nil {
		return fmt.Errorf("lock slot generation: %w", err)
	}

	actualCount, err := u.slotCounter.CountSlotsForDay(ctx, schedule.RoomID, dayStart, dayStart.Add(24*time.Hour))
	if err != nil {
		return fmt.Errorf("count slots for day: %w", err)
	}

	if actualCount >= expectedCount {
		return nil
	}

	slots, err := buildSlots(schedule, dayStart)
	if err != nil {
		return fmt.Errorf("build slots: %w", err)
	}

	if err := u.slotMaterializer.CreateSlots(ctx, slots); err != nil {
		return fmt.Errorf("create slots: %w", err)
	}

	return nil
}

func expectedSlotsCount(schedule model.Schedule) (int, error) {
	startMinutes, endMinutes, _, _, err := parseScheduleWindow(schedule.StartTime, schedule.EndTime)
	if err != nil {
		return 0, ErrInvalidSchedule
	}

	return (endMinutes - startMinutes) / int(slotDuration/time.Minute), nil
}

func warmupDays(today time.Time, days int) []time.Time {
	result := make([]time.Time, 0, days)
	for i := 0; i < days; i++ {
		result = append(result, today.AddDate(0, 0, i))
	}

	return result
}

func buildSlots(schedule model.Schedule, dayStart time.Time) ([]model.Slot, error) {
	startMinutes, endMinutes, _, _, err := parseScheduleWindow(schedule.StartTime, schedule.EndTime)
	if err != nil {
		return nil, ErrInvalidSchedule
	}

	startAt := dayStart.Add(time.Duration(startMinutes) * time.Minute)
	endAt := dayStart.Add(time.Duration(endMinutes) * time.Minute)
	slots := make([]model.Slot, 0, (endMinutes-startMinutes)/int(slotDuration/time.Minute))

	for slotStart := startAt; slotStart.Before(endAt); slotStart = slotStart.Add(slotDuration) {
		slotEnd := slotStart.Add(slotDuration)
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
