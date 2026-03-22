package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"test-backend-1-timur-developer/internal/model"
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

	if _, err := r.pool.Exec(ctx, query.String(), params...); err != nil {
		return fmt.Errorf("create slots: %w", err)
	}

	return nil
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

	rows, err := r.pool.Query(ctx, query, roomID, from, to)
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
