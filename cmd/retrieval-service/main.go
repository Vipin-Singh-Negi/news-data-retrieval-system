package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"news-data-retrieval-system/cmd/retrieval-service/handlers"
	"news-data-retrieval-system/cmd/retrieval-service/repositories"
	"news-data-retrieval-system/cmd/retrieval-service/services"
	"news-data-retrieval-system/internal/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

func main() {
	// Load environment variables FIRST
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
	logFile := filepath.Join(logDir, "retrieval-service.log")
	log.OnInitLogger(logLevel, logFile)

	log.Log.Info("Starting Retrieval Service",
		zap.String("log_level", logLevel),
		zap.String("log_file", logFile))

	// Database connection
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"), os.Getenv("DB_SSLMODE"))

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Log.Fatal("Failed to ping database", zap.Error(err))
	}
	log.Log.Info("Successfully connected to database")

	// Initialize layers (Dependency Injection)
	articleRepo := repositories.NewArticleRepository(db)
	articleService := services.NewArticleService(articleRepo, log)
	articleHandler := handlers.NewArticleHandler(articleService, log)

	// Setup router
	router := gin.Default()
	router.GET("/health", articleHandler.HandleHealth)

	// RESTful endpoints for different retrieval intents
	v1 := router.Group("/api/v1/news")
	{
		v1.GET("/search", articleHandler.HandleSearchArticles)
		v1.GET("/category", articleHandler.HandleCategoryArticles)
		v1.GET("/source", articleHandler.HandleSourceArticles)
		v1.GET("/score", articleHandler.HandleScoreArticles)
		v1.GET("/nearby", articleHandler.HandleNearbyArticles)
	}

	// Legacy endpoint for backward compatibility
	router.POST("/api/v1/retrieve", articleHandler.HandleRetrieve)

	port := os.Getenv("RETRIEVAL_SERVICE_PORT")
	if port == "" {
		port = "8082"
	}

	log.Log.Info("Retrieval Service starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
