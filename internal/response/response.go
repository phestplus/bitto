package response

import (
	"github.com/gin-gonic/gin"
	"github.com/phestplus/bitto/internal/errors"
)

type Response struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, message string, data interface{}) {
	c.JSON(200, Response{
		Code:    "SUCCESS",
		Message: message,
		Data:    data,
	})
}

func Error(c *gin.Context, err error) {
	if appErr, ok := err.(*errors.AppError); ok {
		c.JSON(appErr.Status, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
		return
	}

	// fallback
	c.JSON(500, Response{
		Code:    "INTERNAL_ERROR",
		Message: "Unexpected error",
	})
}
