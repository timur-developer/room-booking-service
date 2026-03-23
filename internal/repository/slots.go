package repository

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/platform/postgres"

	"github.com/jackc/pgx/v5/pgconn"
)

func (r *RoomRepository) CreateSlots(ctx context.Context, slots []model.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	var query strings.Builder
	params := make([]any, 0, len(slots)*5)

	query.WriteString(`
		INSERT INTO slots (id, room_id, schedule_id, start_at, end_at)
		VALUES
	`)

	for i, slot := range slots {
		if i > 0 {
			query.WriteString(",")
		}

		base := i*5 + 1
		query.WriteString(fmt.Sprintf("($%d, $%d, $%d, $%d, $%d)", base, base+1, base+2, base+3, base+4))
		params = append(params, slot.ID, slot.RoomID, slot.ScheduleID, slot.Start, slot.End)
	}

	query.WriteString(`
		ON CONFLICT (room_id, start_at, end_at) DO NOTHING
	`)

	executor := postgres.ExecutorFromContext(ctx, r.pool)
	if _, err := executor.Exec(ctx, query.String(), params...); err != nil {
		return fmt.Errorf("create slots: %w", err)
	}

	return nil
}

func (r *RoomRepository) CountSlotsForDay(ctx context.Context, roomID string, from, to time.Time) (int, error) {
	const query = `
		SELECT COUNT(*)
		FROM slots
		WHERE room_id = $1
			AND start_at >= $2
			AND start_at < $3
	`

	executor := postgres.ExecutorFromContext(ctx, r.pool)
	var count int
	if err := executor.QueryRow(ctx, query, roomID, from, to).Scan(&count); err != nil {
		return 0, fmt.Errorf("count slots for day: %w", err)
	}

	return count, nil
}

func (r *RoomRepository) SetLockTimeout(ctx context.Context, timeout time.Duration) error {
	const query = `
		SELECT set_config('lock_timeout', $1, true)
	`

	executor := postgres.ExecutorFromContext(ctx, r.pool)
	if _, err := executor.Exec(ctx, query, formatPostgresTimeout(timeout)); err != nil {
		return fmt.Errorf("set lock timeout: %w", err)
	}

	return nil
}

func (r *RoomRepository) LockSlotGeneration(ctx context.Context, roomID string, dayStart time.Time) error {
	const query = `
		SELECT pg_advisory_xact_lock($1)
	`

	executor := postgres.ExecutorFromContext(ctx, r.pool)
	if _, err := executor.Exec(ctx, query, slotGenerationLockKey(roomID, dayStart)); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" {
			return model.ErrSlotGenerationTimeout
		}

		return fmt.Errorf("lock slot generation: %w", err)
	}

	return nil
}

func slotGenerationLockKey(roomID string, dayStart time.Time) int64 {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(roomID))
	_, _ = hasher.Write([]byte{'|'})
	_, _ = hasher.Write([]byte(dayStart.UTC().Format(time.DateOnly)))

	return int64(hasher.Sum64())
}

func formatPostgresTimeout(timeout time.Duration) string {
	return fmt.Sprintf("%dms", timeout.Milliseconds())
}

func (r *RoomRepository) ListAvailableSlots(ctx context.Context, roomID string, from, to time.Time) ([]model.Slot, error) {
	const query = `
		SELECT s.id, s.room_id, s.schedule_id, s.start_at, s.end_at
		FROM slots s
		LEFT JOIN bookings b
			ON b.slot_id = s.id
			AND b.status = 'active'
		WHERE s.room_id = $1
			AND s.start_at >= $2
			AND s.start_at < $3
			AND b.id IS NULL
		ORDER BY s.start_at ASC, s.id ASC
	`

	executor := postgres.ExecutorFromContext(ctx, r.pool)
	rows, err := executor.Query(ctx, query, roomID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}
	defer rows.Close()

	slots := make([]model.Slot, 0)
	for rows.Next() {
		var slot model.Slot

		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.ScheduleID, &slot.Start, &slot.End); err != nil {
			return nil, fmt.Errorf("scan available slot: %w", err)
		}

		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate available slots: %w", err)
	}

	return slots, nil
}
