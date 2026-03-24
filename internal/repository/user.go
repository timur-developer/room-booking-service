package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"test-backend-1-timur-developer/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) GetSystemUserByRole(ctx context.Context, role model.Role) (model.User, error) {
	const query = `
		SELECT id, email, role, is_system, created_at
		FROM users
		WHERE role = $1
			AND is_system = TRUE
		LIMIT 1
	`

	var user model.User
	var userRole string

	err := r.pool.QueryRow(ctx, query, string(role)).Scan(&user.ID, &user.Email, &userRole, &user.IsSystem, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, model.ErrUserNotFound
		}

		return model.User{}, fmt.Errorf("get system user by role: %w", err)
	}

	user.Role = model.Role(userRole)

	return user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	const query = `
		INSERT INTO users (id, email, role, password_hash, is_system)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, email, role, is_system, created_at
	`

	var createdUser model.User
	var userRole string

	err := r.pool.QueryRow(
		ctx,
		query,
		user.ID,
		user.Email,
		string(user.Role),
		user.PasswordHash,
		user.IsSystem,
	).Scan(&createdUser.ID, &createdUser.Email, &userRole, &createdUser.IsSystem, &createdUser.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return model.User{}, model.ErrUserEmailAlreadyExists
		}

		return model.User{}, fmt.Errorf("create user: %w", err)
	}

	createdUser.Role = model.Role(userRole)

	return createdUser, nil
}

func (r *UserRepository) GetPasswordUserByEmail(ctx context.Context, email string) (model.User, error) {
	const query = `
		SELECT id, email, role, password_hash, is_system, created_at
		FROM users
		WHERE email = $1
			AND is_system = FALSE
		LIMIT 1
	`

	var user model.User
	var userRole string
	var passwordHash *string
	var createdAt time.Time

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&userRole,
		&passwordHash,
		&user.IsSystem,
		&createdAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, model.ErrUserNotFound
		}

		return model.User{}, fmt.Errorf("get password user by email: %w", err)
	}

	user.Role = model.Role(userRole)
	user.CreatedAt = createdAt
	if passwordHash != nil {
		user.PasswordHash = *passwordHash
	}

	return user, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, userID string) (model.User, error) {
	const query = `
		SELECT id, email, role, password_hash, is_system, created_at
		FROM users
		WHERE id = $1
		LIMIT 1
	`

	var user model.User
	var userRole string
	var passwordHash *string

	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&user.ID,
		&user.Email,
		&userRole,
		&passwordHash,
		&user.IsSystem,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, model.ErrUserNotFound
		}

		return model.User{}, fmt.Errorf("get user by id: %w", err)
	}

	user.Role = model.Role(userRole)
	if passwordHash != nil {
		user.PasswordHash = *passwordHash
	}

	return user, nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
