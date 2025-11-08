package handlers

import (
	"net/http"
	"os"
	"strconv"

	"news-data-retrieval-system/cmd/api-gateway/services"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type SearchHandler struct {
	orchestrator *services.SearchOrchestrator
	logger       *logger.Logger
}

func NewSearchHandler(orchestrator *services.SearchOrchestrator, log *logger.Logger) *SearchHandler {
	return &SearchHandler{
		orchestrator: orchestrator,
		logger:       log,
	}
}

// HandleSearch orchestrates the entire search flow
// Supports both GET (RESTful with query params) and POST (legacy with JSON body)
func (h *SearchHandler) HandleSearch(c *gin.Context) {
	requestID := uuid.New().String()
	loggerMap := map[string]string{
		"request_id": requestID,
		"client_ip":  c.ClientIP(),
	}
	logger := h.logger.WithFields(loggerMap)
	logger.Log.Info("Incoming search request", zap.String("method", c.Request.Method))

	var clientReq models.SearchRequest

	// Support both GET and POST methods for REST compliance
	if c.Request.Method == "GET" {
		// RESTful GET with query parameters
		clientReq.Query = c.DefaultQuery("q", c.Query("query"))
		clientReq.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "0"))
		clientReq.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))
		clientReq.Latitude, _ = strconv.ParseFloat(c.Query("lat"), 64)
		clientReq.Longitude, _ = strconv.ParseFloat(c.Query("lng"), 64)

		if clientReq.Query == "" {
			logger.Log.Error("Missing required query parameter")
			errResp := models.ClientErrorResponse{
				Code:        "INVALID_REQUEST",
				Message:     "Missing required parameter",
				Description: "Query parameter 'q' or 'query' is required",
				RequestID:   requestID,
			}
			c.JSON(http.StatusBadRequest, errResp)
			return
		}
	} else {
		// Legacy POST with JSON body
		if err := c.ShouldBindJSON(&clientReq); err != nil {
			logger.Log.Error("Failed to parse request body", zap.Error(err))

			errResp := models.ClientErrorResponse{
				Code:        "INVALID_REQUEST",
				Message:     "Invalid request format",
				Description: "Failed to parse JSON request body: " + err.Error(),
				RequestID:   requestID,
			}
			c.JSON(http.StatusBadRequest, errResp)
			return
		}
	}

	// Set default pagination values from config
	defaultPageSize := 5
	if envPageSize := os.Getenv("DEFAULT_PAGE_SIZE"); envPageSize != "" {
		if ps, err := strconv.Atoi(envPageSize); err == nil && ps > 0 {
			defaultPageSize = ps
		}
	}

	maxPageSize := 100
	if envMaxPageSize := os.Getenv("MAX_PAGE_SIZE"); envMaxPageSize != "" {
		if mps, err := strconv.Atoi(envMaxPageSize); err == nil && mps > 0 {
			maxPageSize = mps
		}
	}

	limit := clientReq.Limit
	if limit <= 0 {
		limit = defaultPageSize
	} else if limit > maxPageSize {
		limit = maxPageSize // Cap at max page size
	}

	offset := clientReq.Offset
	if offset < 0 {
		offset = 0
	}

	logger.Log.Info("Processing search query",
		zap.String("query", clientReq.Query),
		zap.Int("limit", limit),
		zap.Int("offset", offset))

	// Call orchestrator
	result, err := h.orchestrator.Search(c.Request.Context(), requestID, clientReq.Query, limit, offset)
	if err != nil {
		logger.Log.Error("Search orchestration failed", zap.Error(err))

		errResp := models.ClientErrorResponse{
			Code:        "SEARCH_ORCHESTRATION_FAILED",
			Message:     "Search request failed",
			Description: "Failed to complete search orchestration: " + err.Error(),
			RequestID:   requestID,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	logger.Log.Info("Search completed successfully", zap.Int("articles_returned", len(result.RankedArticles)))

	c.JSON(http.StatusOK, result)
}

// HandleHealth returns service health status
func (h *SearchHandler) HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
