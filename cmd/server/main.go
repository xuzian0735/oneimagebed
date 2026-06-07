package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/onedrive-image-hosting/internal/config"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/handler"
	"github.com/onedrive-image-hosting/internal/middleware"
	"github.com/onedrive-image-hosting/internal/router"
	"github.com/onedrive-image-hosting/internal/service"
	"github.com/onedrive-image-hosting/public"
	"github.com/sirupsen/logrus"
)

func main() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Determine config path
	configPath := os.Getenv("IMG_CONFIG_PATH")
	if configPath == "" {
		execPath, _ := os.Executable()
		dataDir := filepath.Join(filepath.Dir(execPath), "data")
		configPath = filepath.Join(dataDir, "config.json")
	}

	// Load configuration
	cfg, err := config.Load(configPath)
	if err != nil {
		logrus.Fatalf("Failed to load config: %v", err)
	}

	dataDir := filepath.Dir(configPath)
	if cfg.DataDir != "" {
		dataDir = cfg.DataDir
	}

	// Initialize database
	if err := db.Init(&cfg.Database, dataDir); err != nil {
		logrus.Fatalf("Failed to initialize database: %v", err)
	}

	// Create default admin user
	adminPassword, createdAdmin, err := service.CreateDefaultAdmin(os.Getenv("IMG_DEFAULT_ADMIN_PASSWORD"))
	if err != nil {
		logrus.Fatalf("Failed to create default admin user: %v", err)
	}
	if createdAdmin {
		if os.Getenv("IMG_DEFAULT_ADMIN_PASSWORD") != "" {
			logrus.Warn("Default admin user created with password from IMG_DEFAULT_ADMIN_PASSWORD. Please change it after first login.")
		} else {
			logrus.Warnf("Default admin user created with generated password: %s", adminPassword)
			logrus.Warn("Please change the generated admin password immediately. It will not be shown again.")
		}
	}

	// Set default admin token in settings if not exists
	_ = db.GetDB().Exec(
		"INSERT OR IGNORE INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))",
		"admin_token", cfg.AdminToken,
	)

	// Initialize services
	authSvc := service.NewAuthService(cfg.JwtSecret, cfg.TokenExpiresIn)
	settingSvc := service.NewSettingService()
	userSvc := service.NewUserService()
	imageSvc := service.NewImageService(settingSvc, userSvc, cfg.SiteURL)
	statsSvc := service.NewStatsService(settingSvc)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authSvc)
	uploadHandler := handler.NewUploadHandler(imageSvc, settingSvc)
	imageHandler := handler.NewImageHandler(imageSvc)
	adminHandler := handler.NewAdminHandler(userSvc, imageSvc, settingSvc, statsSvc, authSvc, cfg.SiteURL)
	publicHandler := handler.NewPublicHandler(settingSvc, imageSvc)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authSvc, cfg.AdminToken)

	// Setup router with embedded frontend
	var frontendFS = public.Public
	r := router.SetupRouter(
		authHandler,
		uploadHandler,
		imageHandler,
		adminHandler,
		publicHandler,
		cfg.Cors,
		authMiddleware,
		frontendFS,
	)

	// Create HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.ServerPort),
		Handler: r,
	}

	// Print startup info
	logrus.Infof("OneDrive Image Hosting starting on http://localhost:%d", cfg.ServerPort)
	logrus.Info("Static admin token is configured; keep config.json private.")
	logrus.Infof("Data directory: %s", dataDir)

	// Start server
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatalf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server stopped")
}
