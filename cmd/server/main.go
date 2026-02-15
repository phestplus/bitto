package main

import (
	"log"

	"bitto/internal/config"
	"bitto/internal/logger"
	"github.com/gin-gonic/gin"
)

func main() {

	logger.Init("debug")
	logger.Log.Info("Logger initialized")
	config.Load()
	logger.Init(config.Cfg.LogLevel)
	logger.Log.Info("Config loaded", zap.String("env", config.Cfg.AppEnv))
	database.Connect()
	logger.Log.Info("DB Connected")
	router := gin.New()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
