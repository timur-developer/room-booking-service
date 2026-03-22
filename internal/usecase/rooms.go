package usecase

import (
	"context"
	"fmt"
	"strings"

	"test-backend-1-timur-developer/internal/model"

	"github.com/google/uuid"
)

type RoomCreator interface {
	Create(ctx context.Context, room model.Room) (model.Room, error)
}

type RoomReader interface {
	List(ctx context.Context) ([]model.Room, error)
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
