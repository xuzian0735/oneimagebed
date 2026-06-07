package handler

import (
	"testing"

	"github.com/onedrive-image-hosting/internal/config"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/service"
)

func TestMaxUploadRequestBytesDefault(t *testing.T) {
	h := NewUploadHandler(nil, nil)

	if got := h.maxUploadRequestBytes(); got != defaultMaxUploadSize {
		t.Fatalf("default max upload request bytes = %d, want %d", got, defaultMaxUploadSize)
	}
}

func TestMaxUploadRequestBytesFromSettings(t *testing.T) {
	if err := db.Init(&config.DatabaseCfg{Type: "sqlite3", File: "test.db"}, t.TempDir()); err != nil {
		t.Fatalf("init test database: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, err := db.GetDB().DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	settings := service.NewSettingService()
	if err := settings.Set(service.SettingMaxFileSize, "12345"); err != nil {
		t.Fatalf("set max file size: %v", err)
	}

	h := NewUploadHandler(nil, settings)
	if got := h.maxUploadRequestBytes(); got != 12345 {
		t.Fatalf("max upload request bytes = %d, want 12345", got)
	}
}
