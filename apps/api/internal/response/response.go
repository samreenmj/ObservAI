package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func JSON(c *gin.Context, status int, success bool, message string, data interface{}, errors interface{}) {
	c.JSON(status, APIResponse{
		Success: success,
		Message: message,
		Data:    data,
		Errors:  errors,
	})
}

func Success(c *gin.Context, message string, data interface{}) {
	JSON(c, http.StatusOK, true, message, data, nil)
}

func Error(c *gin.Context, status int, message string, errors interface{}) {
	JSON(c, status, false, message, nil, errors)
}
