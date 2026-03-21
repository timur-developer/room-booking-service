package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMinConns = 1
	defaultMaxConns = 10
)

var requiredTables = []string{
	"schema_migrations",
	"users",
	"rooms",
	"room_schedules",
	"slots",
	"bookings",
}

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse db dsn: %w", err)
	}

	cfg.MinConns = defaultMinConns
	cfg.MaxConns = defaultMaxConns

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return pool, nil
}

func EnsureSchema(ctx context.Context, pool *pgxpool.Pool) error {
	var ready bool

	err := pool.QueryRow(ctx, `
		WITH required(name) AS (
			SELECT unnest($1::text[])
		)
		SELECT COUNT(*) = $2
		FROM required r
		JOIN information_schema.tables t
			ON t.table_schema = 'public'
			AND t.table_name = r.name
	`, requiredTables, len(requiredTables)).Scan(&ready)
	if err != nil {
		return fmt.Errorf("check schema readiness: %w", err)
	}

	if !ready {
		return fmt.Errorf("schema is not ready")
	}

	return nil
}
