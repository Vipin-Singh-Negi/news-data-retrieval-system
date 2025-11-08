package handlers

import (
	"fmt"
	"net/http"

	"news-data-retrieval-system/cmd/llm-bridge/services"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type LLMHandler struct {
	extractionService    *services.ExtractionService
	summarizationService *services.SummarizationService
	logger               *logger.Logger
}

func NewLLMHandler(extractionService *services.ExtractionService, summarizationService *services.SummarizationService, log *logger.Logger) *LLMHandler {
	return &LLMHandler{
		extractionService:    extractionService,
		summarizationService: summarizationService,
		logger:               log,
	}
}

// HandleExtraction handles LLM entity and intent extraction
func (h *LLMHandler) HandleExtraction(c *gin.Context) {
	var req models.LlmExtractionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		loggerMap := map[string]string{
			"request_id": req.RequestID,
		}
		logger := h.logger.WithFields(loggerMap)
		logger.Log.Error("Failed to parse extraction request", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "INVALID_EXTRACTION_REQUEST",
			Message:     "Invalid request format",
			Description: "Failed to parse JSON request body for extraction: " + err.Error(),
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
	logger.Log.Info("Processing extraction request", zap.String("query", req.Query))

	response, err := h.extractionService.ExtractIntent(c.Request.Context(), req)
	if err != nil {
		logger.Log.Error("Extraction failed", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "LLM_EXTRACTION_FAILED",
			Message:     "Failed to extract intent and entities",
			Description: "LLM extraction service encountered an error: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	logger.Log.Info("Extraction completed" + fmt.Sprintf("%+v", response))

	c.JSON(http.StatusOK, response)
}

// HandleSummarization handles LLM article summarization
func (h *LLMHandler) HandleSummarization(c *gin.Context) {
	var req models.LlmSummarizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		loggerMap := map[string]string{
			"request_id": req.RequestID,
		}
		logger := h.logger.WithFields(loggerMap)
		logger.Log.Error("Failed to parse summarization request", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "INVALID_SUMMARIZATION_REQUEST",
			Message:     "Invalid request format",
			Description: "Failed to parse JSON request body for summarization: " + err.Error(),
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
	logger.Log.Info("Processing summarization request", zap.Int("articles_count", len(req.Articles)))

	response, err := h.summarizationService.SummarizeArticles(c.Request.Context(), req)
	if err != nil {
		logger.Log.Error("Summarization failed", zap.Error(err))

		errResp := models.InternalErrorResponse{
			Code:        "LLM_SUMMARIZATION_FAILED",
			Message:     "Failed to summarize articles",
			Description: "LLM summarization service encountered an error: " + err.Error(),
			RequestID:   req.RequestID,
			HTTPStatus:  http.StatusInternalServerError,
		}
		c.JSON(http.StatusInternalServerError, errResp)
		return
	}

	logger.Log.Info("Summarization completed", zap.Int("summarized_count", len(response.SummarizedArticles)))

	c.JSON(http.StatusOK, response)
}

// HandleHealth returns service health status
func (h *LLMHandler) HandleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
