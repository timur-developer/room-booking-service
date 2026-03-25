package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"test-backend-1-timur-developer/internal/config"
	"test-backend-1-timur-developer/internal/handler"
	"test-backend-1-timur-developer/internal/platform/clock"
	platformconference "test-backend-1-timur-developer/internal/platform/conference"
	platformjwt "test-backend-1-timur-developer/internal/platform/jwt"
	platformpassword "test-backend-1-timur-developer/internal/platform/password"
	"test-backend-1-timur-developer/internal/platform/postgres"
	"test-backend-1-timur-developer/internal/repository"
	"test-backend-1-timur-developer/internal/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
)

type App struct {
	logger     *slog.Logger
	server     *http.Server
	config     config.Config
	db         *pgxpool.Pool
	clock      clock.Clock
	jwtService *platformjwt.Service
	userRepo   *repository.UserRepository
	roomRepo   *repository.RoomRepository
	slotWarmup usecase.SlotWarmupUsecase
}

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (*App, error) {
	appClock := clock.RealClock{}

	db, err := postgres.NewPool(ctx, cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	userRepo := repository.NewUserRepository(db)
	roomRepo := repository.NewRoomRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	txManager := postgres.NewTxManager(db)
	jwtService := platformjwt.NewService(cfg.JWTSecret, cfg.JWTTTL, appClock)
	conferenceService := platformconference.NewService()
	passwordService := platformpassword.NewService()
	authUsecase := usecase.NewAuthUsecase(userRepo, userRepo, userRepo, passwordService, jwtService)
	roomUsecase := usecase.NewRoomUsecase(
		usecase.RoomDeps{
			RoomCreator:      roomRepo,
			RoomReader:       roomRepo,
			ScheduleCreator:  roomRepo,
			ScheduleReader:   roomRepo,
			ScheduleLister:   roomRepo,
			SlotMaterializer: roomRepo,
			SlotCounter:      roomRepo,
			SlotLocker:       roomRepo,
			SlotReader:       roomRepo,
		},
		txManager,
		appClock,
	)
	slotWarmupUsecase, ok := roomUsecase.(usecase.SlotWarmupUsecase)
	if !ok {
		db.Close()
		return nil, fmt.Errorf("room usecase does not implement slot warmup usecase")
	}
	bookingUsecase := usecase.NewBookingUsecase(
		usecase.BookingDeps{
			BookingCreator:     bookingRepo,
			SlotStateReader:    bookingRepo,
			BookingCanceller:   bookingRepo,
			BookingStateReader: bookingRepo,
			BookingLister:      bookingRepo,
			UserBookingLister:  bookingRepo,
			LinkCreator:        conferenceService,
			LinkSaver:          bookingRepo,
		},
		appClock,
		logger,
	)
	infoHandler := handler.Info(logger)
	authHandler := handler.NewAuthHandler(authUsecase, logger)
	roomHandler := handler.NewRoomHandler(roomUsecase, logger)
	bookingHandler := handler.NewBookingHandler(bookingUsecase, logger)
	registerPublicRoutes := func(r chi.Router) {
		authHandler.RegisterPublic(r)
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
	}
	router := NewRouter(logger, Authenticator(logger, jwtService), infoHandler, registerPublicRoutes, func(r chi.Router) {
		roomHandler.RegisterProtected(r)
		bookingHandler.RegisterProtected(r)
	})

	return &App{
		logger:     logger,
		server:     NewServer(cfg, router),
		config:     cfg,
		db:         db,
		clock:      appClock,
		jwtService: jwtService,
		userRepo:   userRepo,
		roomRepo:   roomRepo,
		slotWarmup: slotWarmupUsecase,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	return a.run(ctx, a.server.Addr, a.server.ListenAndServe)
}

func (a *App) RunWithListener(ctx context.Context, listener net.Listener) error {
	return a.run(ctx, listener.Addr().String(), func() error {
		return a.server.Serve(listener)
	})
}

func (a *App) run(ctx context.Context, addr string, serve func() error) error {
	defer a.db.Close()

	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("starting http server", slog.String("addr", addr))
		errCh <- serve()
	}()

	a.startSlotWarmupWorker(ctx)

	select {
	case err := <-errCh:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		a.logger.Info("http server shutting down")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.config.ShutdownTimeout)
		defer cancel()

		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}

		err := <-errCh
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return fmt.Errorf("server stopped with error: %w", err)
	}
}

func (a *App) startSlotWarmupWorker(ctx context.Context) {
	if a.slotWarmup == nil {
		return
	}

	go func() {
		runWarmup := func() {
			if err := a.slotWarmup.WarmupFutureSlots(ctx); err != nil {
				a.logger.Error("warmup future slots failed", slog.Any("error", err))
			}
		}

		runWarmup()

		for {
			delay := timeUntilNextUTCMidnight(a.clock.Now().UTC())
			timer := time.NewTimer(delay)

			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				runWarmup()
			}
		}
	}()
}

func timeUntilNextUTCMidnight(now time.Time) time.Duration {
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	return nextMidnight.Sub(now)
}
