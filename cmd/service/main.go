// Package main API сервиса бронирования переговорок.
//
// @title API сервиса бронирования переговорок
// @version 1.0.0
// @description Сервис бронирования переговорок. Все даты и время хранятся и возвращаются в UTC.
// @description /swagger/* — технический публичный endpoint для сгенерированной Swagger UI.
// @description /_info задокументирован как GET согласно ТЗ, но работает с любыми HTTP-методами.
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Используйте схему BearerAuth со значением вида: Bearer <token>
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"test-backend-1-timur-developer/internal/app"
	"test-backend-1-timur-developer/internal/config"

	_ "test-backend-1-timur-developer/docs"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("load config", slog.Any("error", err))
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("init service", slog.Any("error", err))
		os.Exit(1)
	}

	if err := application.Run(ctx); err != nil {
		logger.Error("run service", slog.Any("error", err))
		os.Exit(1)
	}
}
