package handlers

import (
"net/http"

"news-data-retrieval-system/cmd/ranking-service/services"
"news-data-retrieval-system/internal/logger"
"news-data-retrieval-system/internal/models"

"github.com/gin-gonic/gin"
"go.uber.org/zap"
)

type RankingHandler struct {
rankingService *services.RankingService
logger         *logger.Logger
}

func NewRankingHandler(rankingService *services.RankingService, log *logger.Logger) *RankingHandler {
return &RankingHandler{
rankingService: rankingService,
logger:         log,
}
}

// HandleRanking handles the ranking request
func (h *RankingHandler) HandleRanking(c *gin.Context) {
var req models.RankingRequest
if err := c.ShouldBindJSON(&req); err != nil {
loggerMap := map[string]string{
"request_id": req.RequestID,
}
logger := h.logger.WithFields(loggerMap)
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
logger := h.logger.WithFields(loggerMap)
logger.Log.Info("Processing ranking request", zap.Int("articles_count", len(req.Articles)))

// Call ranking service
rankedArticles, err := h.rankingService.RankArticles(c.Request.Context(), req, logger)
if err != nil {
logger.Log.Error("Ranking failed", zap.Error(err))

errResp := models.InternalErrorResponse{
Code:        "RANKING_FAILED",
Message:     "Failed to rank articles",
Description: err.Error(),
RequestID:   req.RequestID,
HTTPStatus:  http.StatusInternalServerError,
}
c.JSON(http.StatusInternalServerError, errResp)
return
}

logger.Log.Info("Ranking complete", zap.Int("ranked_count", len(rankedArticles)))

c.JSON(http.StatusOK, models.RankingResponse{
RequestID:      req.RequestID,
RankedArticles: rankedArticles,
})
}

// HandleHealth returns service health status
func (h *RankingHandler) HandleHealth(c *gin.Context) {
c.JSON(http.StatusOK, gin.H{"status": "healthy"})
}
