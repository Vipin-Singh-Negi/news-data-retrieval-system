package services

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"news-data-retrieval-system/cmd/llm-bridge/clients"
	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
)

type ExtractionService struct {
	redisClient *redis.Client
	llmProvider clients.LLMProvider
	logger      *logger.Logger
}

func NewExtractionService(redisClient *redis.Client, llmProvider clients.LLMProvider, log *logger.Logger) *ExtractionService {
	return &ExtractionService{
		redisClient: redisClient,
		llmProvider: llmProvider,
		logger:      log,
	}
}

func (s *ExtractionService) ExtractIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error) {
	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := s.logger.WithFields(loggerMap)

	hash := sha256.Sum256([]byte(req.Query))
	cacheKey := fmt.Sprintf("llm:extract:%x", hash)

	logger.Log.Debug("Checking cache for extraction", zap.String("cache_key", cacheKey))

	cachedResult, err := s.redisClient.Get(ctx, cacheKey).Result()
	if err == nil {
		var response models.LlmExtractionResponse
		if err := json.Unmarshal([]byte(cachedResult), &response); err == nil {
			logger.Log.Info("Cache hit for extraction")
			return &response, nil
		}
	}

	logger.Log.Info("Cache miss, calling LLM", zap.String("provider", s.llmProvider.GetProviderName()))

	response, err := s.llmProvider.ExtractEntitiesAndIntent(ctx, req)
	if err != nil {
		logger.Log.Error("LLM extraction failed", zap.Error(err))
		return nil, fmt.Errorf("LLM extraction failed: %w", err)
	}

	logger.Log.Info("Extraction completed successfully",
		zap.Int("intents_count", len(response.Data)))

	go func() {
		cacheData, _ := json.Marshal(response)
		if err := s.redisClient.Set(context.Background(), cacheKey, string(cacheData), 1*time.Hour).Err(); err != nil {
			logger.Log.Error("Failed to cache extraction result", zap.Error(err))
		}
	}()

	return response, nil
}
