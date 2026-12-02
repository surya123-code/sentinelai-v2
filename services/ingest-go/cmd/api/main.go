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
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)) /*os.Stdout: Writes logs to standard output—a core Docker/cloud practice (12-Factor App) so containers capture logs automatically without writing log files to disk.*/	
	logger.Info("sentinel ingestion servive initialised")
	cfg := config.Load()
	router := gin.New()
	router.Use(gin.Recovery())
	router.GET("/health", handler.Health)
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
		ReadHeaderTimeout: 5*time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("starting ingest-go server", "port", cfg.Port)
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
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