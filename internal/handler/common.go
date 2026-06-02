package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/onedrive-image-hosting/internal/model"
)

// Success sends a successful JSON response (patterned after OpenList).
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, model.Resp{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}

// Error sends an error JSON response (patterned after OpenList).
// All responses return HTTP 200 with actual status in the Code field.
func Error(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, model.Resp{
		Code:    code,
		Message: message,
		Data:    nil,
	})
}

// SuccessPage sends a paginated response.
func SuccessPage(c *gin.Context, content interface{}, total int64) {
	c.JSON(200, model.Resp{
		Code:    200,
		Message: "success",
		Data: model.PageResp{
			Content: content,
			Total:   total,
		},
	})
}
