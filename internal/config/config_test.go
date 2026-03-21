package config

import "testing"

func TestLoadSuccess(t *testing.T) {
	t.Setenv("APP_DB_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")
	t.Setenv("APP_JWT_SECRET", "secret")
	t.Setenv("APP_JWT_TTL", "2h")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.DBDSN == "" {
		t.Fatal("expected DBDSN to be set")
	}

	if cfg.JWTSecret == "" {
		t.Fatal("expected JWTSecret to be set")
	}

	if cfg.JWTTTL.String() != "2h0m0s" {
		t.Fatalf("unexpected JWT TTL: %s", cfg.JWTTTL)
	}
}

func TestLoadMissingDBDSN(t *testing.T) {
	t.Setenv("APP_DB_DSN", "")
	t.Setenv("APP_JWT_SECRET", "secret")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing APP_DB_DSN")
	}
}

func TestLoadMissingJWTSecret(t *testing.T) {
	t.Setenv("APP_DB_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")
	t.Setenv("APP_JWT_SECRET", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for missing APP_JWT_SECRET")
	}
}

func TestLoadInvalidJWTTTL(t *testing.T) {
	t.Setenv("APP_DB_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")
	t.Setenv("APP_JWT_SECRET", "secret")
	t.Setenv("APP_JWT_TTL", "bad")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid APP_JWT_TTL")
	}
}

func TestLoadNonPositiveJWTTTL(t *testing.T) {
	t.Setenv("APP_DB_DSN", "postgres://postgres:postgres@localhost:5432/app?sslmode=disable")
	t.Setenv("APP_JWT_SECRET", "secret")
	t.Setenv("APP_JWT_TTL", "0s")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-positive APP_JWT_TTL")
	}
}
