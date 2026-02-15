package middleware

import (
	"core-banking-api/internal/errors"
	"core-banking-api/internal/response"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		for _, e := range c.Errors {
			response.Error(c, e.Err)
			return
		}
	}
}