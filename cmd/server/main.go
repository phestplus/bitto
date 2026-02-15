package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	"net/http"
	"go.uber.org/zap" 
	"github.com/gin-gonic/gin"
	"github.com/phestplus/bitto/internal/config"
	"github.com/phestplus/bitto/internal/database"
	"github.com/phestplus/bitto/internal/logger"
	"github.com/phestplus/bitto/internal/middleware"
)


func main() {
	config.Load()
	logger.Init(config.Cfg.LogLevel)
	logger.Log.Info("Config loaded and logger initialized")

	database.Connect()

	router := gin.New()
	router.Use(middleware.RequestLogger(), middleware.ErrorHandler())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", config.Cfg.AppPort),
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Server failed", zap.Error(err))
		}
	}()
	logger.Log.Info("Server started", zap.String("port", config.Cfg.AppPort))

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Log.Info("Server exiting")
}
