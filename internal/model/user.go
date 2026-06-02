package model

import "time"

const (
	RoleAdmin = 0
	RoleUser  = 1
	RoleGuest = 2
)

// User represents a registered user.
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
	PasswordHash string    `json:"-" gorm:"size:128;not null"`
	PwdTS        int64     `json:"-" gorm:"not null;default:0"` // password timestamp for JWT invalidation
	Role         int       `json:"role" gorm:"not null;default:1"` // 0=admin, 1=user, 2=guest
	StorageUsed  int64     `json:"storage_used" gorm:"not null;default:0"`
	StorageLimit int64     `json:"storage_limit" gorm:"not null;default:0"` // 0=unlimited
	Disabled     bool      `json:"disabled" gorm:"not null;default:false"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// IsAdmin returns true if the user has admin role.
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsGuest returns true if the user has guest role.
func (u *User) IsGuest() bool {
	return u.Role == RoleGuest
}

// CanUpload returns true if user has storage quota remaining.
func (u *User) CanUpload(size int64) bool {
	if u.StorageLimit == 0 {
		return true // unlimited
	}
	return u.StorageUsed+size <= u.StorageLimit
}
