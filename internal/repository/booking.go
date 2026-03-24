package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"test-backend-1-timur-developer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{pool: pool}
}

func (r *BookingRepository) CreateBooking(ctx context.Context, booking model.Booking, now time.Time) (*model.Booking, error) {
	const query = `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		SELECT $1, s.id, $2, $3, $4, $5
		FROM slots s
		WHERE s.id = $6
			AND s.start_at >= $7
		ON CONFLICT DO NOTHING
		RETURNING id, slot_id, user_id, status, conference_link, created_at, cancelled_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		booking.ID,
		booking.UserID,
		string(model.BookingStatusActive),
		booking.ConferenceLink,
		now,
		booking.SlotID,
		now,
	)

	createdBooking, err := scanBooking(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("create booking: %w", err)
	}

	return &createdBooking, nil
}

func (r *BookingRepository) GetSlotState(ctx context.Context, slotID string) (model.SlotState, error) {
	const query = `
		SELECT
			s.start_at,
			EXISTS(
				SELECT 1
				FROM bookings b
				WHERE b.slot_id = s.id
					AND b.status = 'active'
			)
		FROM slots s
		WHERE s.id = $1
	`

	var state model.SlotState
	state.Exists = true

	err := r.pool.QueryRow(ctx, query, slotID).Scan(&state.StartAt, &state.HasActiveBooking)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SlotState{}, model.ErrSlotNotFound
		}

		return model.SlotState{}, fmt.Errorf("get slot state: %w", err)
	}

	return state, nil
}

func (r *BookingRepository) CancelBooking(
	ctx context.Context,
	bookingID, userID string,
	cancelledAt time.Time,
) (*model.Booking, error) {
	const query = `
		UPDATE bookings
		SET status = $3,
			cancelled_at = $4
		WHERE id = $1
			AND user_id = $2
			AND status = 'active'
		RETURNING id, slot_id, user_id, status, conference_link, created_at, cancelled_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		bookingID,
		userID,
		string(model.BookingStatusCancelled),
		cancelledAt,
	)

	cancelledBooking, err := scanBooking(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("cancel booking: %w", err)
	}

	return &cancelledBooking, nil
}

func (r *BookingRepository) GetBookingState(ctx context.Context, bookingID string) (model.BookingState, error) {
	const query = `
		SELECT id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		FROM bookings
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, bookingID)
	booking, err := scanBooking(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.BookingState{}, model.ErrBookingNotFound
		}

		return model.BookingState{}, fmt.Errorf("get booking state: %w", err)
	}

	return model.BookingState{
		Exists:  true,
		Booking: booking,
	}, nil
}

func (r *BookingRepository) SaveConferenceLink(ctx context.Context, bookingID, conferenceLink string) (*model.Booking, bool, error) {
	const query = `
		WITH updated AS (
			UPDATE bookings
			SET conference_link = $2
			WHERE id = $1
				AND conference_link IS NULL
			RETURNING id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		)
		SELECT true, id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		FROM updated
		UNION ALL
		SELECT false, b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at, b.cancelled_at
		FROM bookings b
		WHERE b.id = $1
			AND NOT EXISTS (SELECT 1 FROM updated)
		LIMIT 1
	`

	var updated bool
	var booking model.Booking
	var status string

	err := r.pool.QueryRow(ctx, query, bookingID, conferenceLink).Scan(
		&updated,
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
		&booking.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, model.ErrBookingNotFound
		}

		return nil, false, fmt.Errorf("save conference link: %w", err)
	}

	booking.Status = model.BookingStatus(status)

	return &booking, updated, nil
}

func (r *BookingRepository) ListBookings(ctx context.Context, page, pageSize int) ([]model.Booking, int, error) {
	const countQuery = `
		SELECT COUNT(*)
		FROM bookings
	`
	const listQuery = `
		SELECT id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		FROM bookings
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx, listQuery, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]model.Booking, 0)
	for rows.Next() {
		booking, scanErr := scanBooking(rows)
		if scanErr != nil {
			return nil, 0, fmt.Errorf("scan booking: %w", scanErr)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate bookings: %w", err)
	}

	return bookings, total, nil
}

func (r *BookingRepository) ListUserFutureBookings(ctx context.Context, userID string, now time.Time) ([]model.Booking, error) {
	const query = `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at, b.cancelled_at
		FROM bookings b
		INNER JOIN slots s ON s.id = b.slot_id
		WHERE b.user_id = $1
			AND s.start_at >= $2
		ORDER BY s.start_at ASC, b.id ASC
	`

	rows, err := r.pool.Query(ctx, query, userID, now)
	if err != nil {
		return nil, fmt.Errorf("list user future bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]model.Booking, 0)
	for rows.Next() {
		booking, scanErr := scanBooking(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan user future booking: %w", scanErr)
		}

		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user future bookings: %w", err)
	}

	return bookings, nil
}

type bookingScanner interface {
	Scan(dest ...any) error
}

func scanBooking(scanner bookingScanner) (model.Booking, error) {
	var booking model.Booking
	var status string

	err := scanner.Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
		&booking.CancelledAt,
	)
	if err != nil {
		return model.Booking{}, err
	}

	booking.Status = model.BookingStatus(status)

	return booking, nil
}
