package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/api"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/auth"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/config"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/cron"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/instance"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/kline"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/store"
	"github.com/KeLeQuantSaas/KeLeQuantSaas/internal/saas/ws"
)

func main() {
	// 1. Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// 2. Load config
	cfgPath := "config.yaml"
	if p := os.Getenv("QS_CONFIG_PATH"); p != "" {
		cfgPath = p
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}
	logger.Info("Config loaded", zap.String("app_role", cfg.AppRole))

	// 3. Connect to database + AutoMigrate
	db, err := store.NewDB(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	logger.Info("Database connected and migrated")

	// 4. Connect to Redis
	redisClient, err := store.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()
	logger.Info("Redis connected")

	// 5. Initialize auth service (with DB for register/login)
	authSvc := auth.NewService(cfg.JWT.Secret, cfg.JWT.ExpiryHours, db)

	// 6. Initialize WebSocket Hub
	hub := ws.NewHub(authSvc, db, logger)

	// 7. Initialize Instance Manager
	manager := instance.NewManager(db, hub, logger)

	// 8. Initialize Cron Scheduler and start
	scheduler := cron.NewScheduler(db, manager, logger)
	scheduler.Start()

	// 9. Start K-line sync service (background)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fetcher := kline.NewBinanceFetcher(kline.DefaultBinanceBaseURL)
	syncSvc := kline.NewSyncService(db, fetcher, logger, "BTCUSDT", "1h")

	go func() {
		logger.Info("Starting K-line backfill...")
		if err := syncSvc.Backfill(ctx); err != nil {
			logger.Error("K-line backfill failed", zap.Error(err))
		}
		logger.Info("K-line backfill complete, starting continuous sync")
		syncSvc.RunContinuousSync(ctx, 1*time.Minute)
	}()

	// 10. Set up Gin router
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "role": cfg.AppRole})
	})

	// 11. Register all API routes
	api.SetupRoutes(router, api.RouterConfig{
		AuthSvc: authSvc,
		Manager: manager,
		Hub:     hub,
		DB:      db,
		AppRole: cfg.AppRole,
	})

	// 12. Start HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logger.Info("Starting HTTP server", zap.Int("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	// 13. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down...")

	// Stop cron scheduler
	cronCtx := scheduler.Stop()
	<-cronCtx.Done()

	// Cancel K-line sync
	cancel()

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	logger.Info("Server stopped")
}
