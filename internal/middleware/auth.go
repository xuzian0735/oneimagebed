package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/onedrive-image-hosting/internal/service"
)

const (
	// ContextKeyUser stores the authenticated user in the Gin context.
	ContextKeyUser = "user"
	// ContextKeyClaims stores JWT claims in the Gin context.
	ContextKeyClaims = "claims"
)

// AuthMiddleware handles authentication for all routes.
type AuthMiddleware struct {
	authService *service.AuthService
	adminToken  string
}

// NewAuthMiddleware creates a new AuthMiddleware.
func NewAuthMiddleware(authService *service.AuthService, adminToken string) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		adminToken:  adminToken,
	}
}

// Auth is the main authentication middleware. It resolves the user identity
// from JWT token or static admin token, or falls back to guest.
func (m *AuthMiddleware) Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		// Try static admin token first
		if authHeader != "" && m.adminToken != "" {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if subtle.ConstantTimeCompare([]byte(token), []byte(m.adminToken)) == 1 {
				// Act as admin via static token
				c.Set(ContextKeyUser, &model.User{
					ID:       0, // virtual admin
					Username: "admin",
					Role:     model.RoleAdmin,
				})
				c.Next()
				return
			}
		}

		// Try JWT token
		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			user, err := m.authService.ValidateTokenForUser(token)
			if err == nil {
				c.Set(ContextKeyUser, user)
				c.Next()
				return
			}
		}

		// Fall through as guest
		c.Set(ContextKeyUser, &model.User{
			ID:       0,
			Username: "guest",
			Role:     model.RoleGuest,
		})
		c.Next()
	}
}

// AuthRequired blocks requests from unauthenticated users (guests).
func (m *AuthMiddleware) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUser(c)
		if user == nil || user.IsGuest() {
			c.JSON(http.StatusUnauthorized, model.Resp{
				Code:    401,
				Message: "Authentication required",
				Data:    nil,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// AuthAdmin blocks requests from non-admin users.
func (m *AuthMiddleware) AuthAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		user := GetUser(c)
		if user == nil || !user.IsAdmin() {
			c.JSON(http.StatusForbidden, model.Resp{
				Code:    403,
				Message: "Admin privileges required",
				Data:    nil,
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// GetUser extracts the authenticated user from the Gin context.
func GetUser(c *gin.Context) *model.User {
	if user, exists := c.Get(ContextKeyUser); exists {
		if u, ok := user.(*model.User); ok {
			return u
		}
	}
	return nil
}

// MustGetUser extracts the user or panics (for routes that require auth).
func MustGetUser(c *gin.Context) *model.User {
	user := GetUser(c)
	if user == nil {
		panic("user not found in context - Auth middleware required")
	}
	return user
}
