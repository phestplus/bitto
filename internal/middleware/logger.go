package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/phestplus/bitto/internal/logger"
	"go.uber.org/zap"
)


func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		logger.Log.Info("Request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
		)
	}
}
