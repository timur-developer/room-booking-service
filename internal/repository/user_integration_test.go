//go:build integration
// +build integration

package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
)

func TestUserRepositoryGetSystemUserByRole(t *testing.T) {
	db := newIntegrationTestDB(t)

	admin, err := db.userRepo.GetSystemUserByRole(context.Background(), model.RoleAdmin)
	if err != nil {
		t.Fatalf("GetSystemUserByRole(admin) returned error: %v", err)
	}

	if admin.ID != "00000000-0000-0000-0000-000000000001" || !admin.IsSystem || admin.Role != model.RoleAdmin {
		t.Fatalf("unexpected admin user: %#v", admin)
	}

	user, err := db.userRepo.GetSystemUserByRole(context.Background(), model.RoleUser)
	if err != nil {
		t.Fatalf("GetSystemUserByRole(user) returned error: %v", err)
	}

	if user.ID != "00000000-0000-0000-0000-000000000002" || !user.IsSystem || user.Role != model.RoleUser {
		t.Fatalf("unexpected system user: %#v", user)
	}
}

func TestUserRepositoryGetSystemUserByRoleNotFound(t *testing.T) {
	db := newIntegrationTestDB(t)

	if _, err := db.pool.Exec(context.Background(), `DELETE FROM users WHERE role = 'admin' AND is_system = TRUE`); err != nil {
		t.Fatalf("delete system admin: %v", err)
	}

	_, err := db.userRepo.GetSystemUserByRole(context.Background(), model.RoleAdmin)
	if !errors.Is(err, model.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserRepositoryCreateUser(t *testing.T) {
	db := newIntegrationTestDB(t)

	user := model.User{
		ID:           "10000000-0000-0000-0000-000000000001",
		Email:        "user@example.test",
		Role:         model.RoleUser,
		PasswordHash: "hashed-password",
	}

	createdUser, err := db.userRepo.CreateUser(context.Background(), user)
	if err != nil {
		t.Fatalf("CreateUser returned error: %v", err)
	}

	if createdUser.ID != user.ID || createdUser.Email != user.Email || createdUser.Role != user.Role || createdUser.IsSystem {
		t.Fatalf("unexpected created user: %#v", createdUser)
	}

	if createdUser.CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt to be set")
	}
}

func TestUserRepositoryCreateUserDuplicateEmail(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertUser(t, model.User{
		ID:           "10000000-0000-0000-0000-000000000001",
		Email:        "duplicate@example.test",
		Role:         model.RoleUser,
		PasswordHash: "hash-1",
		CreatedAt:    now,
	})

	_, err := db.userRepo.CreateUser(context.Background(), model.User{
		ID:           "10000000-0000-0000-0000-000000000002",
		Email:        "duplicate@example.test",
		Role:         model.RoleAdmin,
		PasswordHash: "hash-2",
	})
	if !errors.Is(err, model.ErrUserEmailAlreadyExists) {
		t.Fatalf("expected ErrUserEmailAlreadyExists, got %v", err)
	}
}

func TestUserRepositoryGetPasswordUserByEmail(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertUser(t, model.User{
		ID:           "10000000-0000-0000-0000-000000000003",
		Email:        "password-user@example.test",
		Role:         model.RoleUser,
		PasswordHash: "stored-hash",
		IsSystem:     false,
		CreatedAt:    now,
	})

	user, err := db.userRepo.GetPasswordUserByEmail(context.Background(), "password-user@example.test")
	if err != nil {
		t.Fatalf("GetPasswordUserByEmail returned error: %v", err)
	}

	if user.ID != "10000000-0000-0000-0000-000000000003" || user.PasswordHash != "stored-hash" || user.IsSystem {
		t.Fatalf("unexpected password user: %#v", user)
	}
}

func TestUserRepositoryGetPasswordUserByEmailSkipsSystemUser(t *testing.T) {
	db := newIntegrationTestDB(t)

	_, err := db.userRepo.GetPasswordUserByEmail(context.Background(), "system-admin@booking.test")
	if !errors.Is(err, model.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestUserRepositoryGetUserByID(t *testing.T) {
	db := newIntegrationTestDB(t)

	now := time.Date(2026, time.March, 24, 10, 0, 0, 0, time.UTC)
	db.insertUser(t, model.User{
		ID:           "10000000-0000-0000-0000-000000000004",
		Email:        "by-id@example.test",
		Role:         model.RoleAdmin,
		PasswordHash: "hash-value",
		CreatedAt:    now,
	})

	user, err := db.userRepo.GetUserByID(context.Background(), "10000000-0000-0000-0000-000000000004")
	if err != nil {
		t.Fatalf("GetUserByID returned error: %v", err)
	}

	if user.Email != "by-id@example.test" || user.Role != model.RoleAdmin || user.PasswordHash != "hash-value" {
		t.Fatalf("unexpected user: %#v", user)
	}
}

func TestUserRepositoryGetUserByIDNotFound(t *testing.T) {
	db := newIntegrationTestDB(t)

	_, err := db.userRepo.GetUserByID(context.Background(), "10000000-0000-0000-0000-000000000099")
	if !errors.Is(err, model.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}
