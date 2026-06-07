package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/middleware"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/onedrive-image-hosting/internal/onedrive"
	"github.com/onedrive-image-hosting/internal/service"
)

// AdminHandler handles admin management endpoints.
type AdminHandler struct {
	userService    *service.UserService
	imageService   *service.ImageService
	settingService *service.SettingService
	statsService   *service.StatsService
	authService    *service.AuthService
	siteURL        string
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(
	userService *service.UserService,
	imageService *service.ImageService,
	settingService *service.SettingService,
	statsService *service.StatsService,
	authService *service.AuthService,
	siteURL string,
) *AdminHandler {
	return &AdminHandler{
		userService:    userService,
		imageService:   imageService,
		settingService: settingService,
		statsService:   statsService,
		authService:    authService,
		siteURL:        siteURL,
	}
}

// GetStats handles GET /api/admin/stats
func (h *AdminHandler) GetStats(c *gin.Context) {
	stats, err := h.statsService.GetDashboardStats()
	if err != nil {
		Error(c, 200, 500, "Failed to get stats: "+err.Error())
		return
	}
	Success(c, stats)
}

// ListAllImages handles GET /api/admin/images
func (h *AdminHandler) ListAllImages(c *gin.Context) {
	var req model.ImageSearchReq
	if err := c.ShouldBindQuery(&req); err == nil {
		req.Validate()
	} else {
		req.Page = 1
		req.PerPage = 20
	}

	images, total, err := h.imageService.GetAllImages(&req)
	if err != nil {
		Error(c, 200, 500, "Failed to list images: "+err.Error())
		return
	}

	SuccessPage(c, images, total)
}

// DeleteAnyImage handles DELETE /api/admin/images/:id
func (h *AdminHandler) DeleteAnyImage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Error(c, 200, 400, "Invalid image ID")
		return
	}

	// Admin can delete any image — use admin user ID for audit
	// The image service checks admin role to bypass ownership check
	adminUser := middleware.GetUser(c)
	adminID := adminUser.ID

	if err := h.imageService.DeleteImage(uint(id), adminID); err != nil {
		if err == service.ErrImageNotFound {
			Error(c, 200, 404, "Image not found")
			return
		}
		Error(c, 200, 500, err.Error())
		return
	}

	Success(c, gin.H{"deleted": id})
}

// ListUsers handles GET /api/admin/users
func (h *AdminHandler) ListUsers(c *gin.Context) {
	var pageReq model.PageReq
	if err := c.ShouldBindQuery(&pageReq); err == nil {
		pageReq.Validate()
	} else {
		pageReq.Page = 1
		pageReq.PerPage = 20
	}

	users, total, err := h.userService.GetUsers(pageReq.Page, pageReq.PerPage)
	if err != nil {
		Error(c, 200, 500, "Failed to list users: "+err.Error())
		return
	}

	SuccessPage(c, users, total)
}

// CreateUser handles POST /api/admin/users
func (h *AdminHandler) CreateUser(c *gin.Context) {
	var req struct {
		Username     string `json:"username" binding:"required"`
		Password     string `json:"password" binding:"required"`
		Role         int    `json:"role"`
		StorageLimit int64  `json:"storage_limit"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, 200, 400, "Invalid request")
		return
	}

	if req.Role < 0 || req.Role > 2 {
		req.Role = model.RoleUser
	}

	user, err := h.userService.CreateUser(req.Username, req.Password, req.Role, req.StorageLimit)
	if err != nil {
		if err == service.ErrUsernameTaken {
			Error(c, 200, 409, "Username already exists")
			return
		}
		Error(c, 200, 500, err.Error())
		return
	}

	Success(c, user)
}

// UpdateUser handles PUT /api/admin/users/:id
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Error(c, 200, 400, "Invalid user ID")
		return
	}

	var req struct {
		Password     *string `json:"password"`
		Role         *int    `json:"role"`
		StorageLimit *int64  `json:"storage_limit"`
		Disabled     *bool   `json:"disabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, 200, 400, "Invalid request body")
		return
	}

	if err := h.userService.UpdateUser(uint(id), service.UserUpdate{
		Password:     req.Password,
		Role:         req.Role,
		StorageLimit: req.StorageLimit,
		Disabled:     req.Disabled,
	}); err != nil {
		switch err {
		case service.ErrUserNotFound:
			Error(c, 200, 404, "User not found")
		case service.ErrInvalidRole, service.ErrInvalidStorageLimit:
			Error(c, 200, 400, err.Error())
		case service.ErrCannotDeleteAdmin:
			Error(c, 200, 403, "Cannot disable or demote the last active admin user")
		default:
			Error(c, 200, 500, err.Error())
		}
		return
	}

	Success(c, gin.H{"updated": id})
}

// DeleteUser handles DELETE /api/admin/users/:id
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Error(c, 200, 400, "Invalid user ID")
		return
	}

	currentUser := middleware.GetUser(c)
	var currentUserID uint
	if currentUser != nil {
		currentUserID = currentUser.ID
	}
	if err := h.userService.DeleteUser(uint(id), currentUserID); err != nil {
		switch err {
		case service.ErrUserNotFound:
			Error(c, 200, 404, "User not found")
		case service.ErrCannotDeleteSelf:
			Error(c, 200, 403, "Cannot delete yourself")
		case service.ErrCannotDeleteAdmin:
			Error(c, 200, 403, "Cannot delete the last admin user")
		default:
			Error(c, 200, 500, err.Error())
		}
		return
	}

	Success(c, gin.H{"deleted": id})
}

// GetSettings handles GET /api/admin/settings
func (h *AdminHandler) GetSettings(c *gin.Context) {
	settings, err := h.settingService.GetAll()
	if err != nil {
		Error(c, 200, 500, "Failed to get settings: "+err.Error())
		return
	}

	// Strip sensitive values for display
	safeSettings := make(map[string]string)
	for k, v := range settings {
		if isSensitiveSetting(k) && v != "" {
			safeSettings[k] = "***"
		} else {
			safeSettings[k] = v
		}
	}

	Success(c, safeSettings)
}

func isSensitiveSetting(key string) bool {
	switch key {
	case service.SettingClientSecret,
		service.SettingRefreshToken,
		service.SettingAccessToken,
		service.SettingApiToken,
		service.SettingAdminToken:
		return true
	default:
		return false
	}
}

// UpdateSettings handles PUT /api/admin/settings
func (h *AdminHandler) UpdateSettings(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, 200, 400, "Invalid settings format")
		return
	}

	if err := h.settingService.SetMultiple(req); err != nil {
		Error(c, 200, 500, "Failed to save settings: "+err.Error())
		return
	}

	Success(c, gin.H{"saved": len(req)})
}

// GetOAuthURL handles GET /api/admin/onedrive/auth-url
func (h *AdminHandler) GetOAuthURL(c *gin.Context) {
	apiURL, _ := h.settingService.Get(service.SettingApiURL)
	clientID, _ := h.settingService.Get(service.SettingClientID)
	redirectURI, _ := h.settingService.Get(service.SettingRedirectURI)
	region, _ := h.settingService.Get(service.SettingRegion)

	// Proxy mode: use the proxy's auth flow
	if apiURL != "" {
		// In proxy mode, redirect_uri is the proxy's callback URL.
		// The auth URL needs to be obtained from the proxy service.
		Success(c, gin.H{
			"url":     apiURL,
			"mode":    "proxy",
			"message": "Using proxy API. Open the proxy URL in browser to authorize.",
		})
		return
	}

	if clientID == "" || redirectURI == "" {
		Error(c, 200, 400, "Please configure Client ID and Redirect URI first")
		return
	}

	if region == "" {
		region = "global"
	}

	authURL := onedrive.AuthURL(clientID, redirectURI, region)
	Success(c, gin.H{"url": authURL, "mode": "direct"})
}

// OAuthCallback handles POST /api/admin/onedrive/callback
func (h *AdminHandler) OAuthCallback(c *gin.Context) {
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusOK, 400, "Authorization code is required")
		return
	}

	clientID, _ := h.settingService.Get(service.SettingClientID)
	clientSecret, _ := h.settingService.Get(service.SettingClientSecret)
	redirectURI, _ := h.settingService.Get(service.SettingRedirectURI)
	region, _ := h.settingService.Get(service.SettingRegion)

	if region == "" {
		region = "global"
	}

	tokenResp, err := onedrive.ExchangeCode(clientID, clientSecret, redirectURI, req.Code, region)
	if err != nil {
		Error(c, http.StatusOK, 500, "Failed to exchange authorization code: "+err.Error())
		return
	}

	// Store tokens
	h.settingService.Set(service.SettingAccessToken, tokenResp.AccessToken)
	h.settingService.Set(service.SettingRefreshToken, tokenResp.RefreshToken)

	Success(c, gin.H{
		"message":    "OneDrive connected successfully",
		"expires_in": tokenResp.ExpiresIn,
	})
}

// OAuthStatus handles GET /api/admin/onedrive/status
func (h *AdminHandler) OAuthStatus(c *gin.Context) {
	configured := h.settingService.HasOneDriveConfig()
	hasClientID := false
	if clientID, _ := h.settingService.Get(service.SettingClientID); clientID != "" {
		hasClientID = true
	}
	apiURL, _ := h.settingService.Get(service.SettingApiURL)
	proxyMode := apiURL != ""

	Success(c, gin.H{
		"configured":    configured,
		"has_client_id": hasClientID,
		"proxy_mode":    proxyMode,
	})
}
