package repository

import (
	"context"
	"errors"
	"fmt"

	"test-backend-1-timur-developer/internal/model"

	"github.com/jackc/pgx/v5"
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
		SELECT id, email, role, is_system
		FROM users
		WHERE role = $1
			AND is_system = TRUE
		LIMIT 1
	`

	var user model.User
	var userRole string

	err := r.pool.QueryRow(ctx, query, string(role)).Scan(&user.ID, &user.Email, &userRole, &user.IsSystem)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.User{}, model.ErrUserNotFound
		}

		return model.User{}, fmt.Errorf("get system user by role: %w", err)
	}

	user.Role = model.Role(userRole)

	return user, nil
}
