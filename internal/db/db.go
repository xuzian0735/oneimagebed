package db

import (
	"fmt"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"github.com/onedrive-image-hosting/internal/config"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var db *gorm.DB

// Init initializes the database connection and runs auto-migration.
func Init(cfg *config.DatabaseCfg, dataDir string) error {
	if cfg.Type != "sqlite3" {
		return fmt.Errorf("unsupported database type: %s (only sqlite3 is currently supported)", cfg.Type)
	}

	dbPath := cfg.File
	if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(dataDir, dbPath)
	}

	var err error
	db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	// Auto-migrate models
	if err := db.AutoMigrate(
		&model.User{},
		&model.Image{},
		&model.Setting{},
	); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	logrus.Info("Database initialized successfully")
	return nil
}

// GetDB returns the global database instance.
func GetDB() *gorm.DB {
	return db
}
