package services

import (
	"context"
	"fmt"

	"news-data-retrieval-system/cmd/api-gateway/clients"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"go.uber.org/zap"
)

type SearchOrchestrator struct {
	llmClient             *clients.LLMBridgeClient
	retrievalBridgeClient *clients.RetrievalBridgeClient
	rankingClient         *clients.RankingClient
	logger                *logger.Logger
}

func NewSearchOrchestrator(
	llmClient *clients.LLMBridgeClient,
	retrievalBridgeClient *clients.RetrievalBridgeClient,
	rankingClient *clients.RankingClient,
	log *logger.Logger,
) *SearchOrchestrator {
	return &SearchOrchestrator{
		llmClient:             llmClient,
		retrievalBridgeClient: retrievalBridgeClient,
		rankingClient:         rankingClient,
		logger:                log,
	}
}

// Search orchestrates the complete search flow: LLM -> Retrieval -> Ranking -> Summarization
func (s *SearchOrchestrator) Search(ctx context.Context, requestID, query string, limit, offset int) (*models.SearchResponse, error) {
	loggerMap := map[string]string{
		"request_id": requestID,
	}
	logger := s.logger.WithFields(loggerMap)

	logger.Log.Debug("Starting search orchestration",
		zap.String("query", query),
		zap.Int("limit", limit),
		zap.Int("offset", offset))

	// Step 1: LLM Extraction
	logger.Log.Debug("Step 1: Calling LLM Bridge for entity extraction")

	extractionResp, err := s.llmClient.ExtractIntent(ctx, models.LlmExtractionRequest{
		RequestID: requestID,
		Query:     query,
	})
	if err != nil {
		logger.Log.Error("LLM extraction failed",
			zap.String("query", query),
			zap.Error(err))
		return nil, fmt.Errorf("LLM extraction failed: %w", err)
	}

	logger.Log.Info("LLM extraction completed",
		zap.Int("intent_count", len(extractionResp.Data)))

	// Step 2: Call Retrieval Bridge Service
	logger.Log.Debug("Step 2: Calling Retrieval Bridge Service")

	// Fetch more articles than needed to account for filtering/ranking
	// We'll apply pagination after ranking
	retrievalResp, err := s.retrievalBridgeClient.FetchArticles(ctx, models.RetrievalBridgeRequest{
		RequestID: requestID,
		Intents:   extractionResp.Data,
		Limit:     100, // Fetch more articles for better ranking
		Offset:    0,
	})
	if err != nil {
		logger.Log.Error("Article retrieval failed", zap.Error(err))
		return nil, fmt.Errorf("article retrieval failed: %w", err)
	}

	logger.Log.Info("Articles retrieved", zap.Int("articles_count", len(retrievalResp.Articles)))

	// If no articles found, return early
	if len(retrievalResp.Articles) == 0 {
		logger.Log.Warn("No articles found for query", zap.String("query", query))
		return &models.SearchResponse{
			RequestID:      requestID,
			RankedArticles: []models.Article{},
		}, nil
	}

	// Step 3: Article Ranking
	logger.Log.Debug("Step 3: Calling Ranking Service", zap.Int("articles_to_rank", len(retrievalResp.Articles)))

	rankingResp, err := s.rankingClient.RankArticles(ctx, models.RankingRequest{
		RequestID: requestID,
		Query:     query,
		Intents:   extractionResp.Data, // Pass intents for intent-based ranking
		Articles:  retrievalResp.Articles,
	})
	if err != nil {
		logger.Log.Error("Article ranking failed", zap.Error(err))
		return nil, fmt.Errorf("article ranking failed: %w", err)
	}

	logger.Log.Info("Articles ranked successfully", zap.Int("ranked_count", len(rankingResp.RankedArticles)))

	// Apply pagination to ranked results
	paginatedArticles := applyPagination(rankingResp.RankedArticles, limit, offset)
	logger.Log.Debug("Applied pagination",
		zap.Int("total_ranked", len(rankingResp.RankedArticles)),
		zap.Int("returned", len(paginatedArticles)),
		zap.Int("limit", limit),
		zap.Int("offset", offset))

	return &models.SearchResponse{
		RequestID:      requestID,
		RankedArticles: paginatedArticles,
	}, nil
}

// applyPagination applies limit and offset to the ranked articles
func applyPagination(articles []models.Article, limit, offset int) []models.Article {
	total := len(articles)

	// If offset is beyond total, return empty
	if offset >= total {
		return []models.Article{}
	}

	// Calculate end index
	end := offset + limit
	if end > total {
		end = total
	}

	return articles[offset:end]
}
