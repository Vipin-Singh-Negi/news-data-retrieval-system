package main

import (
	"fmt"
	"os"
	"path/filepath"

	"news-data-retrieval-system/cmd/ranking-service/clients"
	"news-data-retrieval-system/cmd/ranking-service/handlers"
	"news-data-retrieval-system/cmd/ranking-service/services"
	"news-data-retrieval-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

var log *logger.Logger

func main() {
	// Load environment variables FIRST
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: No .env file found")
	}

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
	logFile := filepath.Join(logDir, "ranking-service.log")
	log.OnInitLogger(logLevel, logFile)

	log.Log.Info("Starting Ranking Service",
		zap.String("log_level", logLevel),
		zap.String("log_file", logFile))

	// Initialize clients
	llmClient := clients.NewLLMBridgeClient()

	// Initialize services
	rankingService := services.NewRankingService(llmClient)

	// Initialize handlers
	rankingHandler := handlers.NewRankingHandler(rankingService, log)

	// Setup router
	router := gin.Default()
	router.GET("/health", rankingHandler.HandleHealth)
	router.POST("/api/v1/rank", rankingHandler.HandleRanking)

	port := os.Getenv("RANKING_SERVICE_PORT")
	if port == "" {
		port = "8083"
	}

	log.Log.Info("Ranking Service starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
