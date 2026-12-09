package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/config"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/handler"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/middleware"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/repository"
	"github.com/surya123-code/sentinelai-v2/services/ingest-go/internal/service"
)

const maxRequestBodyBytes = 1 << 20 // 1 MB

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	eventRepo := repository.NewMemoryEventRepo()
	eventSvc := service.NewEventService(eventRepo)
	eventHandler := handler.NewEventHandler(eventSvc, logger)

	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", handler.Health)

	v1 := router.Group("/api/v1")
	v1.Use(middleware.Bodylimit(maxRequestBodyBytes))
	v1.Use(middleware.APIkeyauth(cfg.IngestAPIkey))
	v1.POST("/events", eventHandler.IngestEvent)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting ingest-go server", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("forced shutdown", "error", err)
		os.Exit(1)
	}
	logger.Info("server stopped cleanly")
}