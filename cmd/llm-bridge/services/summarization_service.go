package services

import (
	"context"
	"fmt"
	"time"

	"news-data-retrieval-system/cmd/llm-bridge/clients"
	"news-data-retrieval-system/cmd/llm-bridge/repositories"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

type SummarizationService struct {
	redisClient *redis.Client
	llmProvider clients.LLMProvider
	summaryRepo *repositories.SummaryRepository
	logger      *logger.Logger
}

func NewSummarizationService(redisClient *redis.Client, llmProvider clients.LLMProvider, summaryRepo *repositories.SummaryRepository, log *logger.Logger) *SummarizationService {
	return &SummarizationService{
		redisClient: redisClient,
		llmProvider: llmProvider,
		summaryRepo: summaryRepo,
		logger:      log,
	}
}

func (s *SummarizationService) SummarizeArticles(ctx context.Context, req models.LlmSummarizationRequest) (*models.LlmSummarizationResponse, error) {
	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := s.logger.WithFields(loggerMap)

	cachedArticles := []models.Article{}
	articlesToSummarize := []models.Article{}

	logger.Log.Debug("Checking cache for article summaries", zap.Int("total_articles", len(req.Articles)))

	// Check Redis cache first, then DB if not in cache
	for _, article := range req.Articles {
		cacheKey := fmt.Sprintf("llm:summary:%s", article.ID)
		cachedSummary, err := s.redisClient.Get(ctx, cacheKey).Result()

		if err == nil {
			// Found in Redis cache
			article.LlmSummary = cachedSummary
			cachedArticles = append(cachedArticles, article)
			logger.Log.Debug("Summary found in Redis cache", zap.String("article_id", article.ID))
		} else {
			// Not in Redis, check database
			dbSummary, err := s.summaryRepo.GetArticleSummary(
				repositories.GetSummaryParams{ArticleID: article.ID},
				logger,
			)

			if err == nil && dbSummary != nil {
				// Found in database, populate Redis cache
				article.LlmSummary = dbSummary.Summary
				cachedArticles = append(cachedArticles, article)
				logger.Log.Debug("Summary found in database, caching to Redis",
					zap.String("article_id", article.ID))

				// Asynchronously cache to Redis
				go func(key, summary string) {
					if err := s.redisClient.Set(context.Background(), key, summary, 7*24*time.Hour).Err(); err != nil {
						logger.Log.Error("Failed to cache summary to Redis",
							zap.String("article_id", article.ID),
							zap.Error(err))
					}
				}(cacheKey, dbSummary.Summary)
			} else {
				// Not found anywhere, needs LLM summarization
				articlesToSummarize = append(articlesToSummarize, article)
			}
		}
	}

	logger.Log.Info("Summarization cache check",
		zap.Int("redis_hits", len(cachedArticles)-len(articlesToSummarize)),
		zap.Int("db_hits", len(cachedArticles)),
		zap.Int("cache_misses", len(articlesToSummarize)))

	if len(articlesToSummarize) > 0 {
		logger.Log.Info("Calling LLM for summarization",
			zap.String("provider", s.llmProvider.GetProviderName()),
			zap.Int("count", len(articlesToSummarize)))

		summarizedArticles, err := s.llmProvider.SummarizeArticles(ctx, articlesToSummarize)
		if err != nil {
			logger.Log.Error("Summarization failed", zap.Error(err))
			return nil, fmt.Errorf("LLM summarization failed: %w", err)
		}

		logger.Log.Info("Summarization completed successfully",
			zap.Int("count", len(summarizedArticles)))

		// Persist summaries to both Redis and PostgreSQL
		go func() {
			for _, article := range summarizedArticles {
				// Save to PostgreSQL database
				_, err := s.summaryRepo.UpsertArticleSummary(
					repositories.UpsertSummaryParams{
						ArticleID: article.ID,
						Summary:   article.LlmSummary,
					},
					logger,
				)
				if err != nil {
					logger.Log.Error("Failed to persist summary to database",
						zap.String("article_id", article.ID),
						zap.Error(err))
				} else {
					logger.Log.Debug("Summary persisted to database",
						zap.String("article_id", article.ID))
				}

				// Save to Redis cache
				cacheKey := fmt.Sprintf("llm:summary:%s", article.ID)
				if err := s.redisClient.Set(context.Background(), cacheKey, article.LlmSummary, 7*24*time.Hour).Err(); err != nil {
					logger.Log.Error("Failed to cache summary to Redis",
						zap.String("article_id", article.ID),
						zap.Error(err))
				} else {
					logger.Log.Debug("Summary cached to Redis",
						zap.String("article_id", article.ID))
				}
			}
		}()

		cachedArticles = append(cachedArticles, summarizedArticles...)
	} else {
		logger.Log.Info("All summaries served from cache")
	}

	return &models.LlmSummarizationResponse{
		RequestID:          req.RequestID,
		SummarizedArticles: cachedArticles,
	}, nil
}
