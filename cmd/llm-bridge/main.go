package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"news-data-retrieval-system/cmd/llm-bridge/clients"
	"news-data-retrieval-system/cmd/llm-bridge/handlers"
	"news-data-retrieval-system/cmd/llm-bridge/repositories"
	"news-data-retrieval-system/cmd/llm-bridge/services"
	"news-data-retrieval-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

var log *logger.Logger

func main() {
	// Load environment variables FIRST
	if err := godotenv.Load(); err != nil {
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
	logFile := filepath.Join(logDir, "llm-bridge.log")
	log.OnInitLogger(logLevel, logFile)

	log.Log.Info("Starting LLM Bridge Service",
		zap.String("log_level", logLevel),
		zap.String("log_file", logFile))

	log.Log.Info("Environment variables loaded from .env file")

	// Initialize Redis client
	redisAddr := fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT"))
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
	})

	log.Log.Debug("Connecting to Redis", zap.String("address", redisAddr))

	// Test Redis connection
	ctx := context.Background()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.Log.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	log.Log.Info("Successfully connected to Redis")

	// Initialize PostgreSQL database connection
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), os.Getenv("DB_SSLMODE"))

	log.Log.Debug("Connecting to PostgreSQL database")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Log.Fatal("Failed to ping database", zap.Error(err))
	}
	log.Log.Info("Successfully connected to PostgreSQL database")

	// Initialize LLM provider using factory
	llmProvider, err := clients.NewLLMProvider()
	if err != nil {
		log.Log.Fatal("Failed to initialize LLM provider", zap.Error(err))
	}
	log.Log.Info("LLM provider initialized", zap.String("provider", llmProvider.GetProviderName()))

	// Initialize repository layer
	log.Log.Debug("Initializing summary repository")
	summaryRepo := repositories.NewSummaryRepository(db)

	// Initialize services
	log.Log.Debug("Initializing extraction and summarization services")
	extractionService := services.NewExtractionService(redisClient, llmProvider, log)
	summarizationService := services.NewSummarizationService(redisClient, llmProvider, summaryRepo, log)

	// Initialize handlers
	log.Log.Debug("Initializing HTTP handlers")
	llmHandler := handlers.NewLLMHandler(extractionService, summarizationService, log)

	// Initialize Gin router
	log.Log.Debug("Initializing Gin router")
	router := gin.Default()

	// Register routes
	router.GET("/health", llmHandler.HandleHealth)
	router.POST("/api/v1/llm/extract", llmHandler.HandleExtraction)
	router.POST("/api/v1/llm/summarize", llmHandler.HandleSummarization)

	log.Log.Info("LLM Bridge routes registered",
		zap.String("health_check", "GET /health"),
		zap.String("extraction", "POST /api/v1/llm/extract"),
		zap.String("summarization", "POST /api/v1/llm/summarize"))

	// Start server
	port := os.Getenv("LLM_BRIDGE_PORT")
	if port == "" {
		port = "8081"
	}

	log.Log.Info("LLM Bridge Service starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
