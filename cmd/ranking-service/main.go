package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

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

	router := gin.Default()
	router.GET("/health", handleHealth)
	router.POST("/api/v1/rank", handleRanking)

	port := os.Getenv("RANKING_SERVICE_PORT")
	if port == "" {
		port = "8083"
	}

	log.Log.Info("Ranking Service starting", zap.String("port", port))
	if err := router.Run(":" + port); err != nil {
		log.Log.Fatal("Failed to start server", zap.Error(err))
	}
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}

func handleRanking(c *gin.Context) {
	var req models.RankingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		loggerMap := map[string]string{
			"request_id": req.RequestID,
		}
		logger := log.WithFields(loggerMap)
		logger.Log.Error("Invalid request format", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "INVALID_RANKING_REQUEST",
			Message:     "Invalid request format",
			Description: "Failed to parse JSON request body for ranking: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusBadRequest,
		}
		c.JSON(http.StatusBadRequest, errResp)
		return
	}

	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := log.WithFields(loggerMap)
	logger.Log.Info("Processing ranking request", zap.Int("articles_count", len(req.Articles)))

	summarizationReq := models.LlmSummarizationRequest{
		RequestID: req.RequestID,
		Articles:  req.Articles,
	}

	llmBridgeURL := os.Getenv("LLM_BRIDGE_URL")
	if llmBridgeURL == "" {
		llmBridgeURL = fmt.Sprintf("http://localhost:%s", os.Getenv("LLM_BRIDGE_PORT"))
	}

	logger.Log.Debug("Calling LLM Bridge for summarization", zap.String("url", llmBridgeURL))

	jsonData, _ := json.Marshal(summarizationReq)
	resp, err := http.Post(llmBridgeURL+"/api/v1/llm/summarize",
		"application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Log.Error("Failed to call LLM Bridge", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "LLM_BRIDGE_CONNECTION_FAILED",
			Message:     "Failed to connect to LLM Bridge service",
			Description: "Could not establish connection to LLM Bridge for summarization: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Log.Error("LLM Bridge returned error",
			zap.Int("status_code", resp.StatusCode),
			zap.String("body", string(body)))

		errResp := models.InternalErrorResponse{
			Code:        "LLM_SUMMARIZATION_SERVICE_ERROR",
			Message:     "LLM Bridge returned an error",
			Description: fmt.Sprintf("LLM Bridge service returned status %d: %s", resp.StatusCode, string(body)),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	var summarizationResp models.LlmSummarizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&summarizationResp); err != nil {
		logger.Log.Error("Failed to decode LLM response", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "LLM_RESPONSE_DECODE_FAILED",
			Message:     "Failed to parse LLM Bridge response",
			Description: "Could not decode summarization response from LLM Bridge: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	logger.Log.Debug("Applying intent-based ranking",
		zap.Int("intent_count", len(req.Intents)))

	// Apply intent-based ranking
	rankedArticles := rankByIntents(summarizationResp.SummarizedArticles, req.Intents, req.Latitude, req.Longitude, logger)

	logger.Log.Info("Ranking complete", zap.Int("ranked_count", len(rankedArticles)))

	c.JSON(http.StatusOK, models.RankingResponse{
		RequestID:      req.RequestID,
		RankedArticles: rankedArticles,
	})
}

// rankByIntents applies intent-based ranking strategies
func rankByIntents(articles []models.Article, intents []models.IntentEntity, userLat, userLng float64, logger *logger.Logger) []models.Article {
	if len(intents) == 0 {
		// No intents, return articles sorted by relevance score (default)
		logger.Log.Debug("No intents provided, using default relevance score ranking")
		sort.Slice(articles, func(i, j int) bool {
			return articles[i].RelevanceScore > articles[j].RelevanceScore
		})
		return articles
	}

	// Determine primary ranking strategy based on intents
	// Priority: nearby > search > score > category/source
	var primaryIntent string
	for _, intent := range intents {
		if intent.Intent == "nearby" {
			primaryIntent = "nearby"
			break
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "search" {
				primaryIntent = "search"
				break
			}
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "score" {
				primaryIntent = "score"
				break
			}
		}
	}
	if primaryIntent == "" {
		for _, intent := range intents {
			if intent.Intent == "category" || intent.Intent == "source" {
				primaryIntent = "date"
				break
			}
		}
	}

	logger.Log.Debug("Applying ranking strategy", zap.String("primary_intent", primaryIntent))

	// Apply ranking based on primary intent
	switch primaryIntent {
	case "nearby":
		rankByDistance(articles, userLat, userLng)
	case "search":
		rankBySearch(articles, intents)
	case "score":
		rankByRelevanceScore(articles)
	case "date":
		rankByPublicationDate(articles)
	default:
		rankByRelevanceScore(articles)
	}

	return articles
}

// rankByDistance sorts articles by distance from user location (ascending)
func rankByDistance(articles []models.Article, userLat, userLng float64) {
	sort.Slice(articles, func(i, j int) bool {
		distI := haversineDistance(userLat, userLng, articles[i].Latitude, articles[i].Longitude)
		distJ := haversineDistance(userLat, userLng, articles[j].Latitude, articles[j].Longitude)
		return distI < distJ
	})
}

// rankByRelevanceScore sorts articles by relevance score (descending)
func rankByRelevanceScore(articles []models.Article) {
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].RelevanceScore > articles[j].RelevanceScore
	})
}

// rankByPublicationDate sorts articles by publication date (descending - newest first)
func rankByPublicationDate(articles []models.Article) {
	sort.Slice(articles, func(i, j int) bool {
		return articles[i].PublicationDate > articles[j].PublicationDate
	})
}

// rankBySearch sorts by combined relevance score and text matching
func rankBySearch(articles []models.Article, intents []models.IntentEntity) {
	// Extract search entities
	searchEntities := []string{}
	for _, intent := range intents {
		if intent.Intent == "search" {
			searchEntities = append(searchEntities, intent.Entities...)
		}
	}

	// Calculate combined score: relevance_score + text_match_bonus
	type scoredArticle struct {
		article       models.Article
		combinedScore float64
	}

	scoredArticles := make([]scoredArticle, len(articles))
	for i, article := range articles {
		textMatchScore := calculateTextMatchScore(article, searchEntities)
		combinedScore := article.RelevanceScore + textMatchScore
		scoredArticles[i] = scoredArticle{
			article:       article,
			combinedScore: combinedScore,
		}
	}

	// Sort by combined score
	sort.Slice(scoredArticles, func(i, j int) bool {
		return scoredArticles[i].combinedScore > scoredArticles[j].combinedScore
	})

	// Extract sorted articles
	for i, sa := range scoredArticles {
		articles[i] = sa.article
	}
}

// calculateTextMatchScore calculates bonus score based on search entity matches in title/description
func calculateTextMatchScore(article models.Article, searchEntities []string) float64 {
	if len(searchEntities) == 0 {
		return 0.0
	}

	matchScore := 0.0
	articleText := strings.ToLower(article.Title + " " + article.Description)

	for _, entity := range searchEntities {
		entityLower := strings.ToLower(entity)
		// Title match: 0.3 bonus per entity
		if strings.Contains(strings.ToLower(article.Title), entityLower) {
			matchScore += 0.3
		}
		// Description match: 0.1 bonus per entity
		if strings.Contains(strings.ToLower(article.Description), entityLower) {
			matchScore += 0.1
		}
		// Count occurrences in full text: 0.05 per occurrence (max 0.2)
		occurrences := strings.Count(articleText, entityLower)
		matchScore += math.Min(float64(occurrences)*0.05, 0.2)
	}

	return matchScore
}

// haversineDistance calculates distance between two lat/lng points in kilometers
func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0

	// Convert to radians
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	// Haversine formula
	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}
