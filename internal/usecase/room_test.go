package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

type stubRoomRepository struct {
	createRoom model.Room
	createErr  error
	listRooms  []model.Room
	listErr    error
}

func (s *stubRoomRepository) Create(_ context.Context, room model.Room) (model.Room, error) {
	if s.createErr != nil {
		return model.Room{}, s.createErr
	}

	room.CreatedAt = time.Date(2026, time.March, 21, 12, 0, 0, 0, time.UTC)
	s.createRoom = room

	return room, nil
}

func (s *stubRoomRepository) List(_ context.Context) ([]model.Room, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}

	return s.listRooms, nil
}

func TestRoomUsecaseCreateRoomSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := NewRoomUsecase(repo, repo)
	description := "Quiet room"
	capacity := 6

	room, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleAdmin), "  Focus Room  ", &description, &capacity)
	if err != nil {
		t.Fatalf("CreateRoom returned error: %v", err)
	}

	if room.ID == "" {
		t.Fatal("expected room id to be generated")
	}

	if room.Name != "Focus Room" {
		t.Fatalf("expected trimmed name, got %q", room.Name)
	}

	if repo.createRoom.Name != "Focus Room" {
		t.Fatalf("expected repository to receive trimmed name, got %q", repo.createRoom.Name)
	}
}

func TestRoomUsecaseCreateRoomForbidden(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := NewRoomUsecase(repo, repo)

	_, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleUser), "Room", nil, nil)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestRoomUsecaseListRoomsSuccessForUser(t *testing.T) {
	t.Parallel()

	expectedRooms := []model.Room{{ID: "room-1", Name: "Room 1"}}
	repo := &stubRoomRepository{listRooms: expectedRooms}
	roomUsecase := NewRoomUsecase(repo, repo)

	rooms, err := roomUsecase.ListRooms(context.Background())
	if err != nil {
		t.Fatalf("ListRooms returned error: %v", err)
	}

	if len(rooms) != 1 || rooms[0].ID != "room-1" {
		t.Fatalf("unexpected rooms: %#v", rooms)
	}
}
