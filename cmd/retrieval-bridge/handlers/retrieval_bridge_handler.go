package handlers

import (
	"net/http"

	"news-data-retrieval-system/cmd/retrieval-bridge/services"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type RetrievalBridgeHandler struct {
	service *services.RetrievalBridgeService
	logger  *logger.Logger
}

func NewRetrievalBridgeHandler(service *services.RetrievalBridgeService, log *logger.Logger) *RetrievalBridgeHandler {
	return &RetrievalBridgeHandler{
		service: service,
		logger:  log,
	}
}

// HandleHealth handles health check requests
func (h *RetrievalBridgeHandler) HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "retrieval-bridge",
	})
}

// HandleRetrievalBridge handles retrieval bridge requests
func (h *RetrievalBridgeHandler) HandleRetrievalBridge(c *gin.Context) {
	var req models.RetrievalBridgeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Log.Error("Invalid request payload", zap.Error(err))
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "INVALID_REQUEST",
			Message:     "Invalid request payload",
			Description: err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := h.logger.WithFields(loggerMap)

	logger.Log.Info("Received retrieval bridge request",
		zap.Int("intent_count", len(req.Intents)),
		zap.Int("limit", req.Limit),
		zap.Int("offset", req.Offset))

	// Validate request
	if len(req.Intents) == 0 {
		logger.Log.Warn("No intents provided in request")
		c.JSON(http.StatusBadRequest, models.InternalErrorResponse{
			Code:        "NO_INTENTS",
			Message:     "No intents provided",
			Description: "Request must contain at least one intent",
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusBadRequest,
		})
		return
	}

	// Call service to fetch and intersect articles
	resp, err := h.service.FetchArticles(c.Request.Context(), req)
	if err != nil {
		logger.Log.Error("Failed to fetch articles", zap.Error(err))
		c.JSON(http.StatusInternalServerError, models.InternalErrorResponse{
			Code:        "RETRIEVAL_FAILED",
			Message:     "Failed to fetch articles",
			Description: err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		})
		return
	}

	logger.Log.Info("Successfully processed retrieval bridge request",
		zap.Int("articles_count", len(resp.Articles)))

	c.JSON(http.StatusOK, resp)
}
