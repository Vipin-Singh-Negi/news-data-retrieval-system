package main

import (
	"fmt"
	"os"
	"path/filepath"

	"news-data-retrieval-system/cmd/api-gateway/clients"
	"news-data-retrieval-system/cmd/api-gateway/handlers"
	"news-data-retrieval-system/cmd/api-gateway/services"
	"news-data-retrieval-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

var log *logger.Logger

func main() {
	// Load environment variables FIRST
	if err := godotenv.Load(); err != nil {
		// Logger not initialized yet, can't log this
		fmt.Println("Warning: No .env file found, using system environment variables")
	}

	// Initialize logger
	log = &logger.Logger{}
	logDir := os.Getenv("LOG_DIR")
	if logDir == "" {
		logDir = "./logs"
	}
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	os.MkdirAll(logDir, 0755)
	logFile := filepath.Join(logDir, "api-gateway.log")
	log.OnInitLogger(logLevel, logFile)

	log.Log.Info("Starting API Gateway Service",
		zap.String("log_level", logLevel),
		zap.String("log_file", logFile))

	log.Log.Info("Environment variables loaded from .env file")

	// Configure downstream service URLs
	llmBridgePort := os.Getenv("LLM_BRIDGE_PORT")
	if llmBridgePort == "" {
		llmBridgePort = "8081"
	}
	llmBridgeURL := fmt.Sprintf("http://localhost:%s", llmBridgePort)

	retrievalBridgePort := os.Getenv("RETRIEVAL_BRIDGE_PORT")
	if retrievalBridgePort == "" {
		retrievalBridgePort = "8084"
	}
	retrievalBridgeURL := fmt.Sprintf("http://localhost:%s", retrievalBridgePort)

	rankingPort := os.Getenv("RANKING_SERVICE_PORT")
	if rankingPort == "" {
		rankingPort = "8083"
	}
	rankingURL := fmt.Sprintf("http://localhost:%s", rankingPort)

	// Initialize clients
	log.Log.Debug("Initializing service clients")
	llmClient := clients.NewLLMBridgeClient(llmBridgeURL)
	retrievalBridgeClient := clients.NewRetrievalBridgeClient(retrievalBridgeURL, log)
	rankingClient := clients.NewRankingClient(rankingURL)

	// Initialize services
	log.Log.Debug("Initializing orchestration service")
	orchestrator := services.NewSearchOrchestrator(llmClient, retrievalBridgeClient, rankingClient, log)

	// Initialize handlers
	log.Log.Debug("Initializing HTTP handlers")
	searchHandler := handlers.NewSearchHandler(orchestrator, log)

	// Initialize Gin router
	log.Log.Debug("Initializing Gin router")
	router := gin.Default()

	// Register routes
	router.GET("/health", searchHandler.HandleHealth)
	
	// RESTful endpoints
	router.GET("/api/v1/articles", searchHandler.HandleSearch) // RESTful: GET for retrieving resources
	
	// Legacy endpoint for backward compatibility
	router.POST("/api/v1/search", searchHandler.HandleSearch)

	log.Log.Info("API Gateway routes registered",
		zap.String("health_check", "GET /health"),
		zap.String("articles_endpoint", "GET /api/v1/articles"),
		zap.String("legacy_search_endpoint", "POST /api/v1/search"))

	// Start server
	port := os.Getenv("API_GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}

	log.Log.Info("API Gateway starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
