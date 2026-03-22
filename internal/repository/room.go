package repository

import (
	"context"
	"fmt"

	"test-backend-1-timur-developer/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository struct {
	pool *pgxpool.Pool
}

func NewRoomRepository(pool *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{pool: pool}
}

func (r *RoomRepository) Create(ctx context.Context, room model.Room) (model.Room, error) {
	const query = `
		INSERT INTO rooms (id, name, description, capacity)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	createdRoom := room

	err := r.pool.QueryRow(ctx, query, room.ID, room.Name, room.Description, room.Capacity).Scan(&createdRoom.CreatedAt)
	if err != nil {
		return model.Room{}, fmt.Errorf("create room: %w", err)
	}

	return createdRoom, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]model.Room, error) {
	const query = `
		SELECT id, name, description, capacity, created_at
		FROM rooms
		ORDER BY created_at ASC, id ASC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]model.Room, 0)
	for rows.Next() {
		var room model.Room

		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}

		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return rooms, nil
}
