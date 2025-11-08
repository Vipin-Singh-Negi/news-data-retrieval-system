package main

import (
	"fmt"
	"os"
	"path/filepath"

	"news-data-retrieval-system/cmd/retrieval-bridge/handlers"
	"news-data-retrieval-system/cmd/retrieval-bridge/services"
	"news-data-retrieval-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: No .env file found")
	}

	// Initialize logger
	log := &logger.Logger{}
	logDir := os.Getenv("LOG_DIR")
	if logDir == "" {
		logDir = "./logs"
	}
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	_ = os.MkdirAll(logDir, 0755)
	logFile := filepath.Join(logDir, "retrieval-bridge.log")
	log.OnInitLogger(logLevel, logFile)

	log.Log.Info("Starting Retrieval Bridge Service",
		zap.String("log_level", logLevel),
		zap.String("log_file", logFile))

	// Initialize retrieval service client
	retrievalServiceURL := fmt.Sprintf("http://localhost:%s", os.Getenv("RETRIEVAL_SERVICE_PORT"))
	if os.Getenv("RETRIEVAL_SERVICE_PORT") == "" {
		retrievalServiceURL = "http://localhost:8082"
	}

	log.Log.Info("Retrieval Service URL configured", zap.String("url", retrievalServiceURL))

	// Initialize service layer
	log.Log.Debug("Initializing retrieval bridge service")
	bridgeService := services.NewRetrievalBridgeService(retrievalServiceURL, log)

	// Initialize handler
	log.Log.Debug("Initializing HTTP handlers")
	bridgeHandler := handlers.NewRetrievalBridgeHandler(bridgeService, log)

	// Initialize Gin router
	log.Log.Debug("Initializing Gin router")
	router := gin.Default()

	// Register routes
	router.GET("/health", bridgeHandler.HandleHealth)
	router.POST("/api/v1/retrieval-bridge/fetch", bridgeHandler.HandleRetrievalBridge)

	log.Log.Info("Retrieval Bridge routes registered",
		zap.String("health_check", "GET /health"),
		zap.String("fetch", "POST /api/v1/retrieval-bridge/fetch"))

	// Start server
	port := os.Getenv("RETRIEVAL_BRIDGE_PORT")
	if port == "" {
		port = "8084"
	}

	log.Log.Info("Retrieval Bridge Service starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
