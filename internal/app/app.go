package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vozhlak/geoalert/internal/config"
	"github.com/Vozhlak/geoalert/internal/handler"
	pgrepo "github.com/Vozhlak/geoalert/internal/repository/pg"
	redisrepo "github.com/Vozhlak/geoalert/internal/repository/redis"
	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/Vozhlak/geoalert/internal/worker"
	"github.com/Vozhlak/geoalert/pkg/http/middleware"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type Application struct {
	config *config.Config
	server *http.Server
	worker *worker.WebhookWorker
	db     *sql.DB
	redis  *redis.Client
}

func New(config *config.Config) (*Application, error) {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	db, err := pgrepo.NewDB(config)
	if err != nil {
		return nil, fmt.Errorf("db connection failed: %w", err)
	}

	redisClient := redisrepo.NewClient(config.RedisAddr)
	if err = redisClient.Ping(context.Background()).Err(); err != nil {
		db.Close() // Освобождаем БД при ошибке Redis
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	incidentRepo := pgrepo.NewIncidentRepository(db)
	locationRepo := pgrepo.NewLocationCheckRepository(db)

	locationService := service.NewLocationService(incidentRepo, locationRepo, redisClient, config.WebhookURL)
	incidentService := service.NewIncidentService(incidentRepo, redisClient)

	locationHandler := handler.NewLocationHandler(locationService)
	incidentHandler := handler.NewIncidentHandler(incidentService)
	healthHandler := handler.NewHealthHandler(db, redisClient)

	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.SlogLogger(logger))

	RegisterRoutes(router, RouterDeps{
		LocationHandler: locationHandler,
		IncidentHandler: incidentHandler,
		HealthHandler:   healthHandler,
		OperatorApiKey:  config.OperatorAPIKey,
	})

	server := &http.Server{
		Addr:         config.HTTPAddr,
		Handler:      router,
		ReadTimeout:  config.AppReadTimeout,
		WriteTimeout: config.AppWriteTimeout,
	}

	webhookWorker := worker.NewWebhookWorker(redisClient, config.WebhookURL, logger, worker.WebhookWorkerConfig{RedisTimeout: 0})

	return &Application{
		config: config,
		server: server,
		worker: webhookWorker,
		db:     db,
		redis:  redisClient,
	}, nil
}

func (a *Application) Run() error {
	// Запуск worker'а в отдельной горутине
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := a.worker.Start(ctx); err != nil {
			slog.Error("worker failed", "error", err)
		}
	}()

	// Запуск HTTP-сервера
	srvErr := make(chan error, 1)
	go func() {
		slog.Info("server starting", "addr", a.server.Addr)
		srvErr <- a.server.ListenAndServe()
	}()

	// Ожидание сигнала завершения
	select {
	case err := <-srvErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server error: %w", err)
		}
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	// Корректное завершение
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	if err := a.db.Close(); err != nil {
		slog.Error("db close error", "error", err)
	}

	if err := a.redis.Close(); err != nil {
		slog.Error("redis close error", "error", err)
	}

	slog.Info("application stopped")

	return nil
}
