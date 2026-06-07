package handler

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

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
	if c.Param("filename") != img.Filename {
		c.String(http.StatusNotFound, "Image not found")
		return
	}

	// Proxy the image from OneDrive direct URL
	if img.DirectURL != "" {
		if !isTrustedImageProxyURL(img.DirectURL) {
			c.String(http.StatusBadGateway, "Invalid image URL")
			return
		}

		reqCtx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, img.DirectURL, nil)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to create image request")
			return
		}

		resp, err := imageProxyClient.Do(req)
		if err != nil {
			c.String(http.StatusInternalServerError, "Failed to fetch image")
			return
		}
		defer resp.Body.Close()

		for k, v := range resp.Header {
			if k == "Content-Type" || k == "Cache-Control" || k == "ETag" || k == "Last-Modified" {
				c.Header(k, v[0])
			}
		}
		c.Header("Cache-Control", "public, max-age=86400")
		c.Status(resp.StatusCode)
		limit := img.Size + 1
		if limit <= 1 {
			limit = 25*1024*1024 + 1
		}
		_, _ = io.Copy(c.Writer, io.LimitReader(resp.Body, limit))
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

var imageProxyClient = &http.Client{
	Timeout: 30 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return http.ErrUseLastResponse
		}
		if !isTrustedImageProxyURL(req.URL.String()) {
			return http.ErrUseLastResponse
		}
		return nil
	},
}

func isTrustedImageProxyURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "1drv.ms":
		return true
	case strings.HasSuffix(host, ".1drv.com"):
		return true
	case strings.HasSuffix(host, ".sharepoint.com"):
		return true
	case host == "onedrive.live.com":
		return true
	default:
		return false
	}
}
