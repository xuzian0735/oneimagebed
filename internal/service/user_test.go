package service

import (
	"errors"
	"testing"
	"time"

	"github.com/onedrive-image-hosting/internal/config"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
)

func setupUserServiceTestDB(t *testing.T) {
	t.Helper()
	if err := db.Init(&config.DatabaseCfg{Type: "sqlite3", File: "test.db"}, t.TempDir()); err != nil {
		t.Fatalf("init test database: %v", err)
	}
	t.Cleanup(func() {
		sqlDB, err := db.GetDB().DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})
}

func createTestUser(t *testing.T, username string, role int, disabled bool) model.User {
	t.Helper()
	user := model.User{
		Username:     username,
		PasswordHash: "hash",
		Role:         role,
		Disabled:     disabled,
		PwdTS:        time.Now().Unix(),
	}
	if err := db.GetDB().Create(&user).Error; err != nil {
		t.Fatalf("create user %s: %v", username, err)
	}
	if role == model.RoleAdmin {
		if err := db.GetDB().Model(&user).Update("role", role).Error; err != nil {
			t.Fatalf("set admin role for %s: %v", username, err)
		}
		user.Role = role
	}
	return user
}

func TestUpdateUserRejectsInvalidFields(t *testing.T) {
	setupUserServiceTestDB(t)
	user := createTestUser(t, "user", model.RoleUser, false)
	svc := NewUserService()

	badRole := 99
	if err := svc.UpdateUser(user.ID, UserUpdate{Role: &badRole}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	badLimit := int64(-1)
	if err := svc.UpdateUser(user.ID, UserUpdate{StorageLimit: &badLimit}); !errors.Is(err, ErrInvalidStorageLimit) {
		t.Fatalf("expected ErrInvalidStorageLimit, got %v", err)
	}
}

func TestUpdateUserProtectsLastActiveAdmin(t *testing.T) {
	setupUserServiceTestDB(t)
	admin := createTestUser(t, "admin", model.RoleAdmin, false)
	svc := NewUserService()

	disabled := true
	if err := svc.UpdateUser(admin.ID, UserUpdate{Disabled: &disabled}); !errors.Is(err, ErrCannotDeleteAdmin) {
		t.Fatalf("expected ErrCannotDeleteAdmin when disabling last admin, got %v", err)
	}

	userRole := model.RoleUser
	if err := svc.UpdateUser(admin.ID, UserUpdate{Role: &userRole}); !errors.Is(err, ErrCannotDeleteAdmin) {
		t.Fatalf("expected ErrCannotDeleteAdmin when demoting last admin, got %v", err)
	}
}

func TestUpdateUserAllowsDisablingAdminWhenAnotherActiveAdminExists(t *testing.T) {
	setupUserServiceTestDB(t)
	admin := createTestUser(t, "admin", model.RoleAdmin, false)
	createTestUser(t, "backup-admin", model.RoleAdmin, false)
	svc := NewUserService()

	disabled := true
	if err := svc.UpdateUser(admin.ID, UserUpdate{Disabled: &disabled}); err != nil {
		t.Fatalf("disable admin with backup should succeed: %v", err)
	}

	var updated model.User
	if err := db.GetDB().First(&updated, admin.ID).Error; err != nil {
		t.Fatalf("load updated admin: %v", err)
	}
	if !updated.Disabled {
		t.Fatal("expected admin to be disabled")
	}
}
