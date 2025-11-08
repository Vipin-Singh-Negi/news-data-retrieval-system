package handlers

import (
	"net/http"

	"news-data-retrieval-system/cmd/retrieval-service/repositories"
	"news-data-retrieval-system/cmd/retrieval-service/services"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ArticleHandler handles HTTP requests for articles
type ArticleHandler struct {
	service *services.ArticleService
	logger  *logger.Logger
}

// NewArticleHandler creates a new article handler
func NewArticleHandler(service *services.ArticleService, log *logger.Logger) *ArticleHandler {
	return &ArticleHandler{
		service: service,
		logger:  log,
	}
}

// HandleSearchArticles handles GET /api/v1/news/search?query=...&limit=...&offset=...
func (h *ArticleHandler) HandleSearchArticles(c *gin.Context) {
	requestID := c.DefaultQuery("request_id", "unknown")
	query := c.Query("query")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	loggerMap := map[string]string{"request_id": requestID}
	logger := h.logger.WithFields(loggerMap)

	if query == "" {
		logger.Log.Error("Missing required parameter: query")
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "MISSING_PARAMETER",
			Message:     "Missing required parameter",
			Description: "The 'query' parameter is required for search",
			RequestID:   requestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	logger.Log.Info("Processing search request", zap.String("query", query))

	articles, err := h.service.SearchArticles(repositories.SearchParams{
		Query:  query,
		Limit:  limit,
		Offset: offset,
	}, logger)
	if err != nil {
		logger.Log.Error("Search failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "SEARCH_FAILED",
			Message:     "Failed to search articles",
			Description: err.Error(),
			RequestID:   requestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Search completed", zap.Int("count", len(articles)))
	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: requestID,
		Articles:  articles,
	})
}

// HandleCategoryArticles handles GET /api/v1/news/category?category=...&limit=...&offset=...
func (h *ArticleHandler) HandleCategoryArticles(c *gin.Context) {
	requestID := c.DefaultQuery("request_id", "unknown")
	category := c.Query("category")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	loggerMap := map[string]string{"request_id": requestID}
	logger := h.logger.WithFields(loggerMap)

	if category == "" {
		logger.Log.Error("Missing required parameter: category")
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "MISSING_PARAMETER",
			Message:     "Missing required parameter",
			Description: "The 'category' parameter is required",
			RequestID:   requestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	logger.Log.Info("Processing category request", zap.String("category", category))

	articles, err := h.service.GetArticlesByCategory(repositories.CategoryParams{
		Category: category,
		Limit:    limit,
		Offset:   offset,
	}, logger)
	if err != nil {
		logger.Log.Error("Category retrieval failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "CATEGORY_RETRIEVAL_FAILED",
			Message:     "Failed to retrieve articles by category",
			Description: err.Error(),
			RequestID:   requestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Category retrieval completed", zap.Int("count", len(articles)))
	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: requestID,
		Articles:  articles,
	})
}

// HandleSourceArticles handles GET /api/v1/news/source?source=...&limit=...&offset=...
func (h *ArticleHandler) HandleSourceArticles(c *gin.Context) {
	requestID := c.DefaultQuery("request_id", "unknown")
	source := c.Query("source")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	loggerMap := map[string]string{"request_id": requestID}
	logger := h.logger.WithFields(loggerMap)

	if source == "" {
		logger.Log.Error("Missing required parameter: source")
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "MISSING_PARAMETER",
			Message:     "Missing required parameter",
			Description: "The 'source' parameter is required",
			RequestID:   requestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	logger.Log.Info("Processing source request", zap.String("source", source))

	articles, err := h.service.GetArticlesBySource(repositories.SourceParams{
		Source: source,
		Limit:  limit,
		Offset: offset,
	}, logger)
	if err != nil {
		logger.Log.Error("Source retrieval failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "SOURCE_RETRIEVAL_FAILED",
			Message:     "Failed to retrieve articles by source",
			Description: err.Error(),
			RequestID:   requestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Source retrieval completed", zap.Int("count", len(articles)))
	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: requestID,
		Articles:  articles,
	})
}

// HandleScoreArticles handles GET /api/v1/news/score?min_score=...&limit=...&offset=...
func (h *ArticleHandler) HandleScoreArticles(c *gin.Context) {
	requestID := c.DefaultQuery("request_id", "unknown")
	minScore := c.DefaultQuery("min_score", "0.7")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	loggerMap := map[string]string{"request_id": requestID}
	logger := h.logger.WithFields(loggerMap)

	logger.Log.Info("Processing score request", zap.String("min_score", minScore))

	articles, err := h.service.GetArticlesByScore(repositories.ScoreParams{
		MinScore: minScore,
		Limit:    limit,
		Offset:   offset,
	}, logger)
	if err != nil {
		logger.Log.Error("Score retrieval failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "SCORE_RETRIEVAL_FAILED",
			Message:     "Failed to retrieve articles by score",
			Description: err.Error(),
			RequestID:   requestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Score retrieval completed", zap.Int("count", len(articles)))
	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: requestID,
		Articles:  articles,
	})
}

// HandleNearbyArticles handles GET /api/v1/news/nearby?lat=...&lon=...&radius=...&limit=...&offset=...
func (h *ArticleHandler) HandleNearbyArticles(c *gin.Context) {
	requestID := c.DefaultQuery("request_id", "unknown")
	lat := c.Query("lat")
	lon := c.Query("lon")
	radius := c.DefaultQuery("radius", "10000") // default 10km in meters
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	loggerMap := map[string]string{"request_id": requestID}
	logger := h.logger.WithFields(loggerMap)

	if lat == "" || lon == "" {
		logger.Log.Error("Missing required parameters: lat and lon")
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "MISSING_PARAMETER",
			Message:     "Missing required parameters",
			Description: "Both 'lat' and 'lon' parameters are required for nearby search",
			RequestID:   requestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	logger.Log.Info("Processing nearby request",
		zap.String("lat", lat),
		zap.String("lon", lon),
		zap.String("radius", radius))

	articles, err := h.service.GetNearbyArticles(repositories.NearbyParams{
		Longitude: lon,
		Latitude:  lat,
		Radius:    radius,
		Limit:     limit,
		Offset:    offset,
	}, logger)
	if err != nil {
		logger.Log.Error("Nearby retrieval failed", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "NEARBY_RETRIEVAL_FAILED",
			Message:     "Failed to retrieve nearby articles",
			Description: err.Error(),
			RequestID:   requestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Nearby retrieval completed", zap.Int("count", len(articles)))
	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: requestID,
		Articles:  articles,
	})
}

// HandleRetrieve is the legacy POST endpoint for backward compatibility
func (h *ArticleHandler) HandleRetrieve(c *gin.Context) {
	var req models.RetrievalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		loggerMap := map[string]string{
			"request_id": req.RequestID,
		}
		logger := h.logger.WithFields(loggerMap)
		logger.Log.Error("Invalid request format", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "INVALID_RETRIEVAL_REQUEST",
			Message:     "Invalid request format",
			Description: "Failed to parse JSON request body for retrieval: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusBadRequest,
		}
		c.JSON(http.StatusBadRequest, errResp)
		return
	}

	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := h.logger.WithFields(loggerMap)
	logger.Log.Info("Processing retrieval request",
		zap.String("search_query", req.SearchQuery),
		zap.String("intent", req.Intent))

	var articles []models.Article
	var err error

	switch req.Intent {
	case "search":
		articles, err = h.service.SearchArticles(repositories.SearchParams{
			Query:  req.SearchQuery,
			Limit:  "20",
			Offset: "0",
		}, logger)
	default:
		articles, err = h.service.SearchArticles(repositories.SearchParams{
			Query:  req.SearchQuery,
			Limit:  "20",
			Offset: "0",
		}, logger)
	}

	if err != nil {
		logger.Log.Error("Article retrieval failed", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "ARTICLE_RETRIEVAL_FAILED",
			Message:     "Failed to retrieve articles from database",
			Description: "Database query or article retrieval encountered an error: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	logger.Log.Info("Articles retrieved", zap.Int("count", len(articles)))

	c.JSON(http.StatusOK, models.RetrievalResponse{
		RequestID: req.RequestID,
		Articles:  articles,
	})
}

// HandleHealth handles health check requests
func (h *ArticleHandler) HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
