package handler

import (
	"net/http"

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

// Error sends an error JSON response with the same code in the response body.
func Error(c *gin.Context, httpStatus int, code int, message string) {
	if httpStatus == http.StatusOK && code >= http.StatusBadRequest && code <= http.StatusNetworkAuthenticationRequired {
		httpStatus = code
	}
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
