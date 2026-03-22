package repository

import (
	"context"
	"errors"
	"fmt"

	"test-backend-1-timur-developer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *RoomRepository) CreateSchedule(ctx context.Context, schedule model.Schedule) (model.Schedule, error) {
	const query = `
		INSERT INTO room_schedules (id, room_id, days_of_week, start_time, end_time)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING created_at
	`

	createdSchedule := schedule

	err := r.pool.QueryRow(
		ctx,
		query,
		schedule.ID,
		schedule.RoomID,
		schedule.DaysOfWeek,
		schedule.StartTime,
		schedule.EndTime,
	).Scan(&createdSchedule.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.ConstraintName {
			case "room_schedules_room_id_key":
				return model.Schedule{}, model.ErrScheduleExists
			case "room_schedules_room_id_fkey":
				return model.Schedule{}, model.ErrRoomNotFound
			}
		}

		return model.Schedule{}, fmt.Errorf("create schedule: %w", err)
	}

	return createdSchedule, nil
}

func (r *RoomRepository) GetScheduleByRoomID(ctx context.Context, roomID string) (*model.Schedule, error) {
	const query = `
		SELECT
			COALESCE(s.id::text, ''),
			COALESCE(s.room_id::text, ''),
			COALESCE(s.days_of_week::integer[], ARRAY[]::integer[]),
			COALESCE(to_char(s.start_time, 'HH24:MI'), ''),
			COALESCE(to_char(s.end_time, 'HH24:MI'), '')
		FROM rooms r
		LEFT JOIN room_schedules s ON s.room_id = r.id
		WHERE r.id = $1
	`

	var scheduleID string
	var scheduleRoomID string
	var daysOfWeek []int32
	var startTime string
	var endTime string

	err := r.pool.QueryRow(ctx, query, roomID).Scan(
		&scheduleID,
		&scheduleRoomID,
		&daysOfWeek,
		&startTime,
		&endTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrRoomNotFound
		}

		return nil, fmt.Errorf("get schedule by room id: %w", err)
	}

	if scheduleID == "" {
		return nil, nil
	}

	scheduleDays := make([]int, 0, len(daysOfWeek))
	for _, day := range daysOfWeek {
		scheduleDays = append(scheduleDays, int(day))
	}

	return &model.Schedule{
		ID:         scheduleID,
		RoomID:     scheduleRoomID,
		DaysOfWeek: scheduleDays,
		StartTime:  startTime,
		EndTime:    endTime,
	}, nil
}
