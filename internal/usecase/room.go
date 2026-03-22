package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"test-backend-1-timur-developer/internal/model"

	"github.com/google/uuid"
)

var ErrForbidden = errors.New("forbidden")

type RoomCreator interface {
	Create(ctx context.Context, room model.Room) (model.Room, error)
}

type RoomReader interface {
	List(ctx context.Context) ([]model.Room, error)
}

type RoomUsecase struct {
	roomCreator RoomCreator
	roomReader  RoomReader
}

func NewRoomUsecase(roomCreator RoomCreator, roomReader RoomReader) *RoomUsecase {
	return &RoomUsecase{
		roomCreator: roomCreator,
		roomReader:  roomReader,
	}
}

func (u *RoomUsecase) CreateRoom(ctx context.Context, role, name string, description *string, capacity *int) (model.Room, error) {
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

func (u *RoomUsecase) ListRooms(ctx context.Context) ([]model.Room, error) {
	rooms, err := u.roomReader.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}

	return rooms, nil
}
