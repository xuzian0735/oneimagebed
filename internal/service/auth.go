package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrUserDisabled       = errors.New("user is disabled")
	ErrTokenExpired       = errors.New("token has expired")
	ErrTokenInvalid       = errors.New("token is invalid")
	ErrPasswordChanged    = errors.New("password has been changed, please login again")
)

// JWTClaims represents the JWT token claims.
type JWTClaims struct {
	Username string `json:"username"`
	PwdTS    int64  `json:"pwd_ts"`
	UserID   uint   `json:"user_id"`
	Role     int    `json:"role"`
	jwt.RegisteredClaims
}

// AuthService handles authentication operations.
type AuthService struct {
	jwtSecret      string
	tokenExpiresIn int // hours
}

// NewAuthService creates a new AuthService.
func NewAuthService(jwtSecret string, tokenExpiresIn int) *AuthService {
	return &AuthService{
		jwtSecret:      jwtSecret,
		tokenExpiresIn: tokenExpiresIn,
	}
}

// Login authenticates a user and returns a JWT token.
func (s *AuthService) Login(username, password string) (string, *model.User, error) {
	var user model.User
	if err := db.GetDB().Where("username = ?", username).First(&user).Error; err != nil {
		return "", nil, ErrInvalidCredentials
	}

	if user.Disabled {
		return "", nil, ErrUserDisabled
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	token, err := s.generateToken(&user)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, &user, nil
}

// generateToken creates a JWT token for the user.
func (s *AuthService) generateToken(user *model.User) (string, error) {
	claims := JWTClaims{
		Username: user.Username,
		PwdTS:    user.PwdTS,
		UserID:   user.ID,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.tokenExpiresIn) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "onedrive-image-hosting",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// ParseToken validates and parses a JWT token string.
func (s *AuthService) ParseToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

// ValidateTokenForUser validates the token and checks the user is still active.
func (s *AuthService) ValidateTokenForUser(tokenString string) (*model.User, error) {
	claims, err := s.ParseToken(tokenString)
	if err != nil {
		return nil, err
	}

	var user model.User
	if err := db.GetDB().Where("username = ?", claims.Username).First(&user).Error; err != nil {
		return nil, ErrTokenInvalid
	}

	if user.Disabled {
		return nil, ErrUserDisabled
	}

	// If password has changed since token was issued
	if user.PwdTS != claims.PwdTS {
		return nil, ErrPasswordChanged
	}

	return &user, nil
}

// HashPassword hashes a plain text password using bcrypt.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CreateDefaultAdmin creates the default admin user if no users exist,
// and ensures the admin account always has the correct admin role.
func CreateDefaultAdmin(initialPassword string) (string, bool, error) {
	var count int64
	db.GetDB().Model(&model.User{}).Count(&count)

	if count == 0 {
		password := initialPassword
		if password == "" {
			var err error
			password, err = randomBootstrapPassword()
			if err != nil {
				return "", false, fmt.Errorf("failed to generate admin password: %w", err)
			}
		}

		hash, err := HashPassword(password)
		if err != nil {
			return "", false, fmt.Errorf("failed to hash default admin password: %w", err)
		}

		admin := model.User{
			Username:     "admin",
			PasswordHash: hash,
			Role:         model.RoleAdmin,
			StorageLimit: 0, // unlimited
			PwdTS:        time.Now().Unix(),
		}

		if err := db.GetDB().Create(&admin).Error; err != nil {
			return "", false, fmt.Errorf("failed to create default admin user: %w", err)
		}

		logrus.Info("Default admin user created (username: admin)")
		return password, true, nil
	} else {
		// Ensure the admin user always has admin role (fix legacy data)
		if err := db.GetDB().Model(&model.User{}).Where("username = ? AND role != ?", "admin", model.RoleAdmin).Update("role", model.RoleAdmin).Error; err != nil {
			return "", false, err
		}
	}

	return "", false, nil
}

func randomBootstrapPassword() (string, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
