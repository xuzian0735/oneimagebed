package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/middleware"
	"github.com/onedrive-image-hosting/internal/model"
	"github.com/onedrive-image-hosting/internal/service"
)

// ImageHandler handles image management endpoints.
type ImageHandler struct {
	imageService *service.ImageService
}

// NewImageHandler creates a new ImageHandler.
func NewImageHandler(imageService *service.ImageService) *ImageHandler {
	return &ImageHandler{imageService: imageService}
}

// ListImages handles GET /api/images
func (h *ImageHandler) ListImages(c *gin.Context) {
	user := middleware.MustGetUser(c)

	var pageReq model.PageReq
	if err := c.ShouldBindQuery(&pageReq); err == nil {
		pageReq.Validate()
	} else {
		pageReq.Page = 1
		pageReq.PerPage = 20
	}

	images, total, err := h.imageService.GetUserImages(user.ID, pageReq.Page, pageReq.PerPage)
	if err != nil {
		Error(c, 200, 500, "Failed to list images: "+err.Error())
		return
	}

	SuccessPage(c, images, total)
}

// GetImage handles GET /api/images/:id
func (h *ImageHandler) GetImage(c *gin.Context) {
	user := middleware.MustGetUser(c)

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Error(c, 200, 400, "Invalid image ID")
		return
	}

	img, err := h.imageService.GetImageByID(uint(id), user.ID)
	if err != nil {
		if err == service.ErrImageNotFound {
			Error(c, 200, 404, "Image not found")
			return
		}
		if err == service.ErrNotOwner {
			Error(c, 200, 403, "Access denied")
			return
		}
		Error(c, 200, 500, err.Error())
		return
	}

	links := h.imageService.GenerateLinkFormats(img)

	Success(c, gin.H{
		"image": img,
		"links": links,
	})
}

// DeleteImage handles DELETE /api/images/:id
func (h *ImageHandler) DeleteImage(c *gin.Context) {
	user := middleware.MustGetUser(c)

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		Error(c, 200, 400, "Invalid image ID")
		return
	}

	if err := h.imageService.DeleteImage(uint(id), user.ID); err != nil {
		if err == service.ErrImageNotFound {
			Error(c, 200, 404, "Image not found")
			return
		}
		if err == service.ErrNotOwner {
			Error(c, 200, 403, "Access denied")
			return
		}
		Error(c, 200, 500, err.Error())
		return
	}

	Success(c, gin.H{"deleted": id})
}

// BatchDeleteImages handles POST /api/images/batch-delete
func (h *ImageHandler) BatchDeleteImages(c *gin.Context) {
	user := middleware.MustGetUser(c)

	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, 200, 400, "Invalid request: ids array required")
		return
	}

	if err := h.imageService.BatchDeleteImages(req.IDs, user.ID); err != nil {
		Error(c, 200, 500, err.Error())
		return
	}

	Success(c, gin.H{"deleted": len(req.IDs)})
}
