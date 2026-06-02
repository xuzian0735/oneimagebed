package service

import (
	"errors"
	"time"

	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrUsernameTaken = errors.New("username is already taken")
	ErrCannotDeleteSelf = errors.New("cannot delete yourself")
	ErrCannotDeleteAdmin = errors.New("cannot disable or delete the last admin")
)

// UserService handles user management.
type UserService struct{}

// NewUserService creates a new UserService.
func NewUserService() *UserService {
	return &UserService{}
}

// GetUsers returns a paginated list of users.
func (s *UserService) GetUsers(page, perPage int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	if err := db.GetDB().Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * perPage
	if err := db.GetDB().Order("id ASC").Offset(offset).Limit(perPage).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetUserByID returns a single user by ID.
func (s *UserService) GetUserByID(id uint) (*model.User, error) {
	var user model.User
	if err := db.GetDB().First(&user, id).Error; err != nil {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

// GetUserByUsername returns a single user by username.
func (s *UserService) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := db.GetDB().Where("username = ?", username).First(&user).Error; err != nil {
		return nil, ErrUserNotFound
	}
	return &user, nil
}

// CreateUser creates a new user.
func (s *UserService) CreateUser(username, password string, role int, storageLimit int64) (*model.User, error) {
	// Check if username exists
	var existing model.User
	if err := db.GetDB().Where("username = ?", username).First(&existing).Error; err == nil {
		return nil, ErrUsernameTaken
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := model.User{
		Username:     username,
		PasswordHash: hash,
		Role:         role,
		StorageLimit: storageLimit,
		PwdTS:        time.Now().Unix(),
	}

	if err := db.GetDB().Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// UpdateUser updates user fields. Password is only updated if non-empty.
func (s *UserService) UpdateUser(id uint, updates map[string]interface{}) error {
	var user model.User
	if err := db.GetDB().First(&user, id).Error; err != nil {
		return ErrUserNotFound
	}

	// Handle password separately (needs hashing)
	if password, ok := updates["password"].(string); ok && password != "" {
		hash, err := HashPassword(password)
		if err != nil {
			return err
		}
		updates["password_hash"] = hash
		updates["pwd_ts"] = time.Now().Unix() // invalidate existing tokens
	}
	delete(updates, "password")
	delete(updates, "id") // protect against ID overwrite

	return db.GetDB().Model(&user).Updates(updates).Error
}

// DeleteUser deletes a user by ID.
func (s *UserService) DeleteUser(id uint, currentUserID uint) error {
	if id == currentUserID {
		return ErrCannotDeleteSelf
	}

	var user model.User
	if err := db.GetDB().First(&user, id).Error; err != nil {
		return ErrUserNotFound
	}

	// Prevent deleting the last admin
	if user.Role == model.RoleAdmin {
		var adminCount int64
		db.GetDB().Model(&model.User{}).Where("role = ?", model.RoleAdmin).Count(&adminCount)
		if adminCount <= 1 {
			return ErrCannotDeleteAdmin
		}
	}

	return db.GetDB().Delete(&user).Error
}

// UpdateStorageUsed updates the user's storage usage.
func (s *UserService) UpdateStorageUsed(userID uint, delta int64) error {
	return db.GetDB().Model(&model.User{}).
		Where("id = ?", userID).
		UpdateColumn("storage_used", gorm.Expr("storage_used + ?", delta)).
		Error
}
