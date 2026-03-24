//go:build integration
// +build integration

package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/model"
	"test-backend-1-timur-developer/internal/platform/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testDBEnv = "TEST_DB_DSN"

type integrationTestDB struct {
	pool      *pgxpool.Pool
	userRepo  *UserRepository
	roomRepo  *RoomRepository
	bookRepo  *BookingRepository
	txManager *postgres.TxManager
}

func newIntegrationTestDB(t *testing.T) *integrationTestDB {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(testDBEnv))
	if dsn == "" {
		t.Skipf("%s is not set", testDBEnv)
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", testDBEnv, err)
	}

	dbName := strings.ToLower(strings.TrimSpace(cfg.ConnConfig.Database))
	if dbName == "" || !strings.Contains(dbName, "test") {
		t.Fatalf("%s must point to a dedicated test database, got %q", testDBEnv, cfg.ConnConfig.Database)
	}

	ctx := context.Background()
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := resetSchema(ctx, pool); err != nil {
		t.Fatalf("reset schema: %v", err)
	}

	if err := applyMigrations(ctx, pool); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	return &integrationTestDB{
		pool:      pool,
		userRepo:  NewUserRepository(pool),
		roomRepo:  NewRoomRepository(pool),
		bookRepo:  NewBookingRepository(pool),
		txManager: postgres.NewTxManager(pool),
	}
}

func resetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	if err := execStatements(ctx, pool, `
		DROP SCHEMA IF EXISTS public CASCADE;
		CREATE SCHEMA public;
	`); err != nil {
		return fmt.Errorf("reset public schema: %w", err)
	}

	return nil
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	migrationDir := filepath.Join("..", "..", "migrations")
	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if strings.HasSuffix(name, ".up.sql") {
			files = append(files, filepath.Join(migrationDir, name))
		}
	}

	sort.Strings(files)

	for _, file := range files {
		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}

		if err := execStatements(ctx, pool, string(sqlBytes)); err != nil {
			return fmt.Errorf("exec migration %s: %w", file, err)
		}
	}

	return nil
}

func execStatements(ctx context.Context, pool *pgxpool.Pool, script string) error {
	statements := strings.Split(script, ";")
	for _, statement := range statements {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}

		if _, err := pool.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}

func (db *integrationTestDB) insertUser(t *testing.T, user model.User) {
	t.Helper()

	_, err := db.pool.Exec(
		context.Background(),
		`INSERT INTO users (id, email, role, password_hash, is_system, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		user.ID,
		user.Email,
		string(user.Role),
		nilIfEmpty(user.PasswordHash),
		user.IsSystem,
		user.CreatedAt,
	)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}
}

func (db *integrationTestDB) insertRoom(t *testing.T, room model.Room) {
	t.Helper()

	_, err := db.pool.Exec(
		context.Background(),
		`INSERT INTO rooms (id, name, description, capacity, created_at) VALUES ($1, $2, $3, $4, $5)`,
		room.ID,
		room.Name,
		room.Description,
		room.Capacity,
		room.CreatedAt,
	)
	if err != nil {
		t.Fatalf("insert room: %v", err)
	}
}

func (db *integrationTestDB) insertSchedule(t *testing.T, schedule model.Schedule) {
	t.Helper()

	days := make([]int32, 0, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		days = append(days, int32(day))
	}

	_, err := db.pool.Exec(
		context.Background(),
		`INSERT INTO room_schedules (id, room_id, days_of_week, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		schedule.ID,
		schedule.RoomID,
		days,
		schedule.StartTime,
		schedule.EndTime,
		schedule.CreatedAt,
	)
	if err != nil {
		t.Fatalf("insert schedule: %v", err)
	}
}

func (db *integrationTestDB) insertSlot(t *testing.T, slot model.Slot, createdAt time.Time) {
	t.Helper()

	_, err := db.pool.Exec(
		context.Background(),
		`INSERT INTO slots (id, room_id, schedule_id, start_at, end_at, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		slot.ID,
		slot.RoomID,
		slot.ScheduleID,
		slot.Start,
		slot.End,
		createdAt,
	)
	if err != nil {
		t.Fatalf("insert slot: %v", err)
	}
}

func (db *integrationTestDB) insertBooking(t *testing.T, booking model.Booking) {
	t.Helper()

	_, err := db.pool.Exec(
		context.Background(),
		`INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at, cancelled_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		string(booking.Status),
		booking.ConferenceLink,
		booking.CreatedAt,
		booking.CancelledAt,
	)
	if err != nil {
		t.Fatalf("insert booking: %v", err)
	}
}

func nilIfEmpty(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}

	return &value
}
