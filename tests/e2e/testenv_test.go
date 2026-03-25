//go:build integration
// +build integration

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"test-backend-1-timur-developer/internal/app"
	"test-backend-1-timur-developer/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	testE2EDBEnv  = "TEST_E2E_DB_DSN"
	userSystemID  = "00000000-0000-0000-0000-000000000002"
	testJWTSecret = "e2e-test-secret"
	testJWTTTL    = 24 * time.Hour
	scheduleStart = "09:00"
	scheduleEnd   = "10:00"
	readinessTTL  = 10 * time.Second
)

type e2eEnv struct {
	client  *http.Client
	baseURL string
	db      *pgxpool.Pool
}

type appRuntime struct {
	done chan struct{}
	mu   sync.Mutex
	err  error
}

func newAppRuntime() *appRuntime {
	return &appRuntime{done: make(chan struct{})}
}

func (r *appRuntime) finish(err error) {
	r.mu.Lock()
	r.err = err
	r.mu.Unlock()
	close(r.done)
}

func (r *appRuntime) Err() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.err
}

type tokenResponse struct {
	Token string `json:"token"`
}

type roomDTO struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
}

type createRoomResponse struct {
	Room roomDTO `json:"room"`
}

type scheduleDTO struct {
	ID         string `json:"id"`
	RoomID     string `json:"roomId"`
	DaysOfWeek []int  `json:"daysOfWeek"`
	StartTime  string `json:"startTime"`
	EndTime    string `json:"endTime"`
}

type createScheduleResponse struct {
	Schedule scheduleDTO `json:"schedule"`
}

type slotDTO struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type listSlotsResponse struct {
	Slots []slotDTO `json:"slots"`
}

type bookingDTO struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"`
	ConferenceLink *string `json:"conferenceLink,omitempty"`
	CreatedAt      *string `json:"createdAt,omitempty"`
}

type createBookingResponse struct {
	Booking bookingDTO `json:"booking"`
}

type listMyBookingsResponse struct {
	Bookings []bookingDTO `json:"bookings"`
}

type cancelBookingResponse struct {
	Booking bookingDTO `json:"booking"`
}

func newE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()

	dsn := strings.TrimSpace(os.Getenv(testE2EDBEnv))
	if dsn == "" {
		t.Fatalf("%s is not set; E2E tests require a dedicated database and do not fall back to TEST_DB_DSN", testE2EDBEnv)
	}

	db := openTestPool(t, dsn)
	resetSchema(t, db)
	applyMigrations(t, db)

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		db.Close()
		t.Fatalf("listen on dynamic test port: %v", err)
	}

	cfg := config.Config{
		HTTPAddr:        listener.Addr().String(),
		LogLevel:        slog.LevelInfo,
		ShutdownTimeout: 10 * time.Second,
		DBDSN:           dsn,
		JWTSecret:       testJWTSecret,
		JWTTTL:          testJWTTTL,
	}

	ctx, cancel := context.WithCancel(context.Background())
	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		cancel()
		_ = listener.Close()
		db.Close()
		t.Fatalf("create app: %v", err)
	}

	runtime := newAppRuntime()
	go func() {
		runtime.finish(application.RunWithListener(ctx, listener))
	}()

	baseURL := "http://" + listener.Addr().String()
	client := &http.Client{Timeout: 5 * time.Second}

	t.Cleanup(func() {
		cancel()

		select {
		case <-runtime.done:
			if err := runtime.Err(); err != nil {
				t.Fatalf("app runtime stopped with error: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("timeout waiting for app shutdown")
		}

		db.Close()
	})

	waitForReady(t, client, baseURL, runtime)

	return &e2eEnv{
		client:  client,
		baseURL: baseURL,
		db:      db,
	}
}

func waitForReady(t *testing.T, client *http.Client, baseURL string, runtime *appRuntime) {
	t.Helper()

	deadline := time.Now().Add(readinessTTL)
	var lastErr error

	for time.Now().Before(deadline) {
		select {
		case <-runtime.done:
			if err := runtime.Err(); err != nil {
				t.Fatalf("app runtime stopped before readiness: %v", err)
			}

			t.Fatal("app runtime stopped before readiness without error")
		default:
		}

		req, err := http.NewRequest(http.MethodGet, baseURL+"/_info", nil)
		if err != nil {
			t.Fatalf("create readiness request: %v", err)
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(50 * time.Millisecond)
			continue
		}

		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			return
		}

		lastErr = fmt.Errorf("unexpected readiness status: %d", resp.StatusCode)
		time.Sleep(50 * time.Millisecond)
	}

	if lastErr != nil {
		t.Fatalf("app did not become ready within %s: %v", readinessTTL, lastErr)
	}

	t.Fatalf("app did not become ready within %s", readinessTTL)
}

func openTestPool(t *testing.T, dsn string) *pgxpool.Pool {
	t.Helper()

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", testE2EDBEnv, err)
	}

	dbName := strings.ToLower(strings.TrimSpace(cfg.ConnConfig.Database))
	if dbName == "" || !strings.Contains(dbName, "test") {
		t.Fatalf("%s must point to a dedicated test database, got %q", testE2EDBEnv, cfg.ConnConfig.Database)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		t.Fatalf("ping test database: %v", err)
	}

	return pool
}

func resetSchema(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	if err := execStatements(context.Background(), pool, `
		DROP SCHEMA IF EXISTS public CASCADE;
		CREATE SCHEMA public;
	`); err != nil {
		t.Fatalf("reset public schema: %v", err)
	}
}

func applyMigrations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	migrationDir := filepath.Join("..", "..", "migrations")
	entries, err := os.ReadDir(migrationDir)
	if err != nil {
		t.Fatalf("read migrations dir: %v", err)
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
			t.Fatalf("read migration %s: %v", file, err)
		}

		if err := execStatements(context.Background(), pool, string(sqlBytes)); err != nil {
			t.Fatalf("exec migration %s: %v", file, err)
		}
	}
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

func (e *e2eEnv) dummyLogin(t *testing.T, role string) string {
	t.Helper()

	var response tokenResponse
	e.postJSON(t, http.MethodPost, "/dummyLogin", "", map[string]any{
		"role": role,
	}, http.StatusOK, &response)

	if strings.TrimSpace(response.Token) == "" {
		t.Fatal("dummyLogin returned empty token")
	}

	return response.Token
}

func (e *e2eEnv) createRoom(t *testing.T, token, name string) createRoomResponse {
	t.Helper()

	var response createRoomResponse
	e.postJSON(t, http.MethodPost, "/rooms/create", token, map[string]any{
		"name": name,
	}, http.StatusCreated, &response)

	if strings.TrimSpace(response.Room.ID) == "" {
		t.Fatal("create room returned empty room.id")
	}

	return response
}

func (e *e2eEnv) createSchedule(t *testing.T, token, roomID string, targetDate time.Time) createScheduleResponse {
	t.Helper()

	var response createScheduleResponse
	e.postJSON(t, http.MethodPost, "/rooms/"+roomID+"/schedule/create", token, map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{apiDayOfWeek(targetDate)},
		"startTime":  scheduleStart,
		"endTime":    scheduleEnd,
	}, http.StatusCreated, &response)

	if strings.TrimSpace(response.Schedule.ID) == "" {
		t.Fatal("create schedule returned empty schedule.id")
	}

	return response
}

func (e *e2eEnv) listSlots(t *testing.T, token, roomID string, targetDate time.Time) listSlotsResponse {
	t.Helper()

	var response listSlotsResponse
	e.getJSON(
		t,
		"/rooms/"+roomID+"/slots/list?date="+targetDate.Format(time.DateOnly),
		token,
		http.StatusOK,
		&response,
	)

	return response
}

func (e *e2eEnv) createBooking(t *testing.T, token, slotID string) createBookingResponse {
	t.Helper()

	var response createBookingResponse
	e.postJSON(t, http.MethodPost, "/bookings/create", token, map[string]any{
		"slotId": slotID,
	}, http.StatusCreated, &response)

	return response
}

func (e *e2eEnv) listMyBookings(t *testing.T, token string) listMyBookingsResponse {
	t.Helper()

	var response listMyBookingsResponse
	e.getJSON(t, "/bookings/my", token, http.StatusOK, &response)

	return response
}

func (e *e2eEnv) cancelBooking(t *testing.T, token, bookingID string) cancelBookingResponse {
	t.Helper()

	var response cancelBookingResponse
	e.postJSON(t, http.MethodPost, "/bookings/"+bookingID+"/cancel", token, map[string]any{}, http.StatusOK, &response)

	return response
}

func (e *e2eEnv) postJSON(
	t *testing.T,
	method, path, token string,
	payload any,
	expectedStatus int,
	dst any,
) {
	t.Helper()

	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}

	req, err := http.NewRequest(method, e.baseURL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	e.doJSON(t, req, expectedStatus, dst)
}

func (e *e2eEnv) getJSON(t *testing.T, path, token string, expectedStatus int, dst any) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, e.baseURL+path, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	e.doJSON(t, req, expectedStatus, dst)
}

func (e *e2eEnv) doJSON(t *testing.T, req *http.Request, expectedStatus int, dst any) {
	t.Helper()

	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("perform request %s %s: %v", req.Method, req.URL.Path, err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			t.Fatalf("close response body: %v", closeErr)
		}
	}()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	if resp.StatusCode != expectedStatus {
		t.Fatalf("unexpected status for %s %s: got %d want %d body=%s", req.Method, req.URL.Path, resp.StatusCode, expectedStatus, strings.TrimSpace(string(rawBody)))
	}

	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("unexpected content type for %s %s: %q", req.Method, req.URL.Path, got)
	}

	if dst == nil {
		return
	}

	if err := json.Unmarshal(rawBody, dst); err != nil {
		t.Fatalf("decode response body for %s %s: %v body=%s", req.Method, req.URL.Path, err, strings.TrimSpace(string(rawBody)))
	}
}

func prepareBookingFlow(t *testing.T, env *e2eEnv) (string, string, createBookingResponse) {
	t.Helper()

	adminToken := env.dummyLogin(t, "admin")
	userToken := env.dummyLogin(t, "user")
	targetDate := nextUTCDay(time.Now().UTC())
	room := env.createRoom(t, adminToken, "E2E Room")
	schedule := env.createSchedule(t, adminToken, room.Room.ID, targetDate)
	slots := env.listSlots(t, userToken, room.Room.ID, targetDate)

	if room.Room.ID != schedule.Schedule.RoomID {
		t.Fatalf("schedule room mismatch: room.id=%s schedule.roomId=%s", room.Room.ID, schedule.Schedule.RoomID)
	}

	if len(slots.Slots) == 0 {
		t.Fatalf("expected non-empty slots list for date %s", targetDate.Format(time.DateOnly))
	}

	booking := env.createBooking(t, userToken, slots.Slots[0].ID)
	return userToken, slots.Slots[0].ID, booking
}

func nextUTCDay(now time.Time) time.Time {
	now = now.UTC()
	return time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
}

func apiDayOfWeek(value time.Time) int {
	weekday := value.UTC().Weekday()
	if weekday == time.Sunday {
		return 7
	}

	return int(weekday)
}

func bookingIDs(bookings []bookingDTO) string {
	ids := make([]string, 0, len(bookings))
	for _, booking := range bookings {
		ids = append(ids, booking.ID)
	}

	return strings.Join(ids, ", ")
}

func roomNameSuffix() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
