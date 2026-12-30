package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ApiResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func SuccessResponse(c *gin.Context, message string, data interface{}, status int) {
	c.JSON(status, ApiResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}
func ErrorResponse(c *gin.Context, message string, status int) {
	c.JSON(status, ApiResponse{
		Success: false,
		Message: message,
	})
}
func InternalServerErrorResponse(c *gin.Context, message string) {
	ErrorResponse(c, message, http.StatusInternalServerError)
}