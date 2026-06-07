package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/middleware"
	"github.com/onedrive-image-hosting/internal/service"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	authService  *service.AuthService
	loginLimiter *LoginRateLimiter
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService:  authService,
		loginLimiter: NewLoginRateLimiter(5, 15*time.Minute, 15*time.Minute),
	}
}

// LoginRequest is the login request body.
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login handles POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusOK, 400, "Username and password are required")
		return
	}

	if retryAfter, ok := h.loginLimiter.Allow(c.ClientIP(), req.Username); !ok {
		seconds := int(retryAfter.Seconds())
		if seconds < 1 {
			seconds = 1
		}
		c.Header("Retry-After", strconv.Itoa(seconds))
		Error(c, http.StatusOK, http.StatusTooManyRequests, "Too many failed login attempts. Please try again later.")
		return
	}

	token, user, err := h.authService.Login(req.Username, req.Password)
	if err != nil {
		h.loginLimiter.RecordFailure(c.ClientIP(), req.Username)
		if err == service.ErrInvalidCredentials {
			Error(c, http.StatusOK, 401, "Invalid username or password")
			return
		}
		if err == service.ErrUserDisabled {
			Error(c, http.StatusOK, 403, "User account is disabled")
			return
		}
		Error(c, http.StatusOK, 500, err.Error())
		return
	}

	h.loginLimiter.Reset(c.ClientIP(), req.Username)
	Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

// GetMe handles GET /api/auth/me
func (h *AuthHandler) GetMe(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil || user.IsGuest() {
		Error(c, http.StatusOK, 401, "Not authenticated")
		return
	}

	Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"role":     user.Role,
	})
}
