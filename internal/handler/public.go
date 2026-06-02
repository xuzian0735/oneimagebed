package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/db"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/onedrive-image-hosting/internal/service"
)

// PublicHandler handles public endpoints.
type PublicHandler struct {
	settingService *service.SettingService
}

// NewPublicHandler creates a new PublicHandler.
func NewPublicHandler(settingService *service.SettingService) *PublicHandler {
	return &PublicHandler{
		settingService: settingService,
	}
}

// SiteConfig handles GET /api/public/site-config
func (h *PublicHandler) SiteConfig(c *gin.Context) {
	settings := h.settingService.GetPublicSettings()

	Success(c, gin.H{
		"site_name":     getOrDefault(settings, service.SettingSiteName, "OneDrive Image Hosting"),
		"site_desc":     getOrDefault(settings, service.SettingSiteDesc, ""),
		"logo_url":      getOrDefault(settings, service.SettingLogoURL, ""),
		"site_url":      getOrDefault(settings, service.SettingSiteURL, ""),
		"guest_upload":  getOrDefault(settings, service.SettingGuestUpload, "false"),
		"max_file_size": getOrDefault(settings, service.SettingMaxFileSize, "20971520"),
	})
}

// ServeImage handles GET /api/public/image/:id/:filename
// It redirects or proxies the image from OneDrive.
func (h *PublicHandler) ServeImage(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid image ID")
		return
	}

	var img model.Image
	if err := db.GetDB().First(&img, uint(id)).Error; err != nil {
		c.String(http.StatusNotFound, "Image not found")
		return
	}

	// Proxy the image from OneDrive direct URL
	if img.DirectURL != "" {
		resp, err := http.Get(img.DirectURL)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to fetch image")
			return
		}
		defer resp.Body.Close()

		for k, v := range resp.Header {
			if k == "Content-Type" || k == "Content-Length" || k == "Cache-Control" || k == "ETag" || k == "Last-Modified" {
				c.Header(k, v[0])
			}
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
		return
	}

	// Fallback: redirect to thumbnail
	if img.ThumbnailURL != "" {
		c.Redirect(http.StatusTemporaryRedirect, img.ThumbnailURL)
		return
	}

	c.String(http.StatusNotFound, "No URL available")
}

func getOrDefault(m map[string]string, key, defaultVal string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return defaultVal
}
