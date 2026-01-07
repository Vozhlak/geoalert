package main

import (
	"context"
	"errors"
	"github.com/Vozhlak/geoalert/internal/app"
	"github.com/Vozhlak/geoalert/internal/config"
	"github.com/Vozhlak/geoalert/internal/handler"
	"github.com/Vozhlak/geoalert/internal/service"
	"github.com/Vozhlak/geoalert/internal/worker"
	"github.com/Vozhlak/geoalert/pkg/http/middleware"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	pgrepo "github.com/Vozhlak/geoalert/internal/repository/pg"
	redisrepo "github.com/Vozhlak/geoalert/internal/repository/redis"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	db, err := pgrepo.NewDB(cfg.DB)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	rdb := redisrepo.NewClient(cfg.RedisAddr)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Error("failed to ping redis", "error", err)
		os.Exit(1)
	}

	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()

	webhookWorker := worker.NewWebhookWorker(rdb, cfg.WebhookURL, slog.Default(), worker.WebhookWorkerConfig{
		RedisTimeout: 0,
	})
	go func() {
		if err = webhookWorker.Start(appCtx); err != nil {
			slog.Error("webhook worker stopped with error", "error", err)
		}
	}()

	incidentRepo := pgrepo.NewIncidentRepository(db)
	locationRepo := pgrepo.NewLocationCheckRepository(db)

	locationService := service.NewLocationService(incidentRepo, locationRepo, rdb, cfg.WebhookURL)
	incidentService := service.NewIncidentService(incidentRepo, rdb)

	locationHandler := handler.NewLocationHandler(locationService)
	incidentHandler := handler.NewIncidentHandler(incidentService)
	healthHandler := handler.NewHealthHandler(db, rdb)

	if os.Getenv("GIN_MODE") != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()

	// Middleware
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())
	router.Use(middleware.SlogLogger(logger))

	// Маршруты
	app.RegisterRoutes(router, app.RouterDeps{
		LocationHandler: locationHandler,
		IncidentHandler: incidentHandler,
		HealthHandler:   healthHandler,
		OperatorKey:     cfg.OperatorAPIKey,
	})

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: router,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("Server starting", "addr", cfg.HTTPAddr)
		if err = srv.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("shutting down server...")

	appCancel()

	// Даём воркеру 2 секунды на завершение
	time.Sleep(2 * time.Second)

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err = srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("failed to shutdown server", "error", err)
	}
}
