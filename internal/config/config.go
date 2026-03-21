package config

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"
)

const (
	defaultHTTPAddr        = ":8080"
	defaultLogLevel        = "info"
	defaultShutdownTimeout = 10 * time.Second
	defaultJWTTTL          = 24 * time.Hour
)

type Config struct {
	HTTPAddr        string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	DBDSN           string
	JWTSecret       string
	JWTTTL          time.Duration
}

func Load() (Config, error) {
	logLevel, err := parseLogLevel(getEnv("APP_LOG_LEVEL", defaultLogLevel))
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := parseDuration(getEnv("APP_SHUTDOWN_TIMEOUT", defaultShutdownTimeout.String()))
	if err != nil {
		return Config{}, fmt.Errorf("parse APP_SHUTDOWN_TIMEOUT: %w", err)
	}

	jwtTTL, err := parseDuration(getEnv("APP_JWT_TTL", defaultJWTTTL.String()))
	if err != nil {
		return Config{}, fmt.Errorf("parse APP_JWT_TTL: %w", err)
	}

	dbDSN, err := getRequiredEnv("APP_DB_DSN")
	if err != nil {
		return Config{}, err
	}

	jwtSecret, err := getRequiredEnv("APP_JWT_SECRET")
	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTPAddr:        getEnv("APP_HTTP_ADDR", defaultHTTPAddr),
		LogLevel:        logLevel,
		ShutdownTimeout: shutdownTimeout,
		DBDSN:           dbDSN,
		JWTSecret:       jwtSecret,
		JWTTTL:          jwtTTL,
	}, nil
}

func getEnv(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	return value
}

func getRequiredEnv(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is required", key)
	}

	return value, nil
}

func parseDuration(value string) (time.Duration, error) {
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}

	return duration, nil
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unsupported APP_LOG_LEVEL: %q", value)
	}
}
