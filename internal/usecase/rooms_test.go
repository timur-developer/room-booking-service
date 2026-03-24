package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

func TestRoomUsecaseCreateRoomSuccess(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})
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
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleUser), "Room", nil, nil)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected ErrForbidden, got %v", err)
	}
}

func TestRoomUsecaseCreateRoomRepositoryError(t *testing.T) {
	t.Parallel()

	createErr := errors.New("insert failed")
	repo := &stubRoomRepository{createErr: createErr}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.CreateRoom(context.Background(), string(model.RoleAdmin), "Room", nil, nil)
	if !errors.Is(err, createErr) {
		t.Fatalf("expected wrapped create error, got %v", err)
	}
}

func TestRoomUsecaseListRoomsSuccessForUser(t *testing.T) {
	t.Parallel()

	expectedRooms := []model.Room{{ID: "room-1", Name: "Room 1"}}
	repo := &stubRoomRepository{listRooms: expectedRooms}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	rooms, err := roomUsecase.ListRooms(context.Background())
	if err != nil {
		t.Fatalf("ListRooms returned error: %v", err)
	}

	if len(rooms) != 1 || rooms[0].ID != "room-1" {
		t.Fatalf("unexpected rooms: %#v", rooms)
	}
}

func TestRoomUsecaseListRoomsRepositoryError(t *testing.T) {
	t.Parallel()

	listErr := errors.New("select failed")
	repo := &stubRoomRepository{listErr: listErr}
	roomUsecase := newRoomUsecaseForTests(repo, time.Time{})

	_, err := roomUsecase.ListRooms(context.Background())
	if !errors.Is(err, listErr) {
		t.Fatalf("expected wrapped list error, got %v", err)
	}
}
