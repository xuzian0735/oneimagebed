package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/middleware"
	"github.com/onedrive-image-hosting/internal/service"
)

// UploadHandler handles file upload endpoints.
type UploadHandler struct {
	imageService   *service.ImageService
	settingService *service.SettingService
}

const (
	defaultMaxUploadSize     int64 = 20 * 1024 * 1024
	multipartRequestOverhead int64 = 1 * 1024 * 1024
)

// NewUploadHandler creates a new UploadHandler.
func NewUploadHandler(imageService *service.ImageService, settingService *service.SettingService) *UploadHandler {
	return &UploadHandler{
		imageService:   imageService,
		settingService: settingService,
	}
}

// Upload handles POST /api/upload (requires login)
func (h *UploadHandler) Upload(c *gin.Context) {
	user := middleware.GetUser(c)
	if user.IsGuest() {
		Error(c, http.StatusOK, 401, "Authentication required for upload")
		return
	}

	h.handleUpload(c, user.ID)
}

// GuestUpload handles POST /api/upload/guest
func (h *UploadHandler) GuestUpload(c *gin.Context) {
	// Check if guest upload is enabled
	guestUpload, _ := h.settingService.Get(service.SettingGuestUpload)
	if guestUpload != "true" {
		Error(c, http.StatusOK, 403, "Guest upload is currently disabled")
		return
	}

	user := middleware.GetUser(c)
	h.handleUpload(c, user.ID)
}

func (h *UploadHandler) handleUpload(c *gin.Context, userID uint) {
	if maxBytes := h.maxUploadRequestBytes(); maxBytes > 0 {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes+multipartRequestOverhead)
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			Error(c, http.StatusOK, http.StatusRequestEntityTooLarge, "Uploaded file is too large.")
			return
		}
		Error(c, http.StatusOK, 400, "No file provided. Use form field 'file'")
		return
	}
	defer file.Close()

	img, links, err := h.imageService.Upload(c.Request.Context(), userID, file, header, nil)
	if err != nil {
		switch err {
		case service.ErrOneDriveNotConfigured:
			Error(c, http.StatusOK, 503, "OneDrive is not configured. Please contact the administrator.")
		case service.ErrFileTypeNotAllowed:
			Error(c, http.StatusOK, 400, "File type not allowed. Only image files are accepted.")
		case service.ErrStorageExceeded:
			Error(c, http.StatusOK, 413, "Storage quota exceeded.")
		default:
			Error(c, http.StatusOK, 500, "Upload failed: "+err.Error())
		}
		return
	}

	Success(c, gin.H{
		"image": img,
		"links": links,
	})
}

func (h *UploadHandler) maxUploadRequestBytes() int64 {
	if h.settingService == nil {
		return defaultMaxUploadSize
	}

	maxSizeStr, _ := h.settingService.Get(service.SettingMaxFileSize)
	if maxSizeStr == "" {
		return defaultMaxUploadSize
	}

	var maxSize int64
	if _, err := fmt.Sscanf(maxSizeStr, "%d", &maxSize); err != nil || maxSize <= 0 {
		return defaultMaxUploadSize
	}
	return maxSize
}
