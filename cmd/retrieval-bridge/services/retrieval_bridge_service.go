package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"go.uber.org/zap"
)

type RetrievalBridgeService struct {
	retrievalServiceURL string
	httpClient          *http.Client
	logger              *logger.Logger
}

func NewRetrievalBridgeService(retrievalServiceURL string, log *logger.Logger) *RetrievalBridgeService {
	return &RetrievalBridgeService{
		retrievalServiceURL: retrievalServiceURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: log,
	}
}

// FetchArticles orchestrates multiple retrieval API calls and finds common articles
func (s *RetrievalBridgeService) FetchArticles(ctx context.Context, req models.RetrievalBridgeRequest) (*models.RetrievalBridgeResponse, error) {
	loggerMap := map[string]string{
		"request_id": req.RequestID,
	}
	logger := s.logger.WithFields(loggerMap)

	logger.Log.Info("Processing retrieval bridge request",
		zap.Int("intent_count", len(req.Intents)),
		zap.Int("limit", req.Limit),
		zap.Int("offset", req.Offset))

	// Separate required and optional intents
	requiredIntents := []models.IntentEntity{}
	optionalIntents := []models.IntentEntity{}

	for _, intent := range req.Intents {
		if intent.Required {
			requiredIntents = append(requiredIntents, intent)
		} else {
			optionalIntents = append(optionalIntents, intent)
		}
	}

	logger.Log.Debug("Intent breakdown",
		zap.Int("required", len(requiredIntents)),
		zap.Int("optional", len(optionalIntents)))

	if len(requiredIntents) == 0 {
		logger.Log.Warn("No required intents found")
		return &models.RetrievalBridgeResponse{
			RequestID: req.RequestID,
			Articles:  []models.Article{},
		}, nil
	}

	// Fetch articles for each required intent
	articleSets := make([]map[string]models.Article, 0, len(requiredIntents))

	for _, intent := range requiredIntents {
		logger.Log.Debug("Fetching articles for intent",
			zap.String("intent", intent.Intent))
		articles, err := s.fetchArticlesForIntent(ctx, intent, req, logger)
		if err != nil {
			logger.Log.Error("Failed to fetch articles for intent",
				zap.String("intent", intent.Intent),
				zap.Error(err))
			return nil, err
		}

		// Convert to map for union
		articleMap := make(map[string]models.Article)
		for _, article := range articles {
			articleMap[article.ID] = article
		}
		articleSets = append(articleSets, articleMap)

		logger.Log.Debug("Fetched articles for intent",
			zap.String("intent", intent.Intent),
			zap.Int("count", len(articles)))
	}

	// Find union of articles across all required intents
	allArticles := s.findUnionArticles(articleSets, logger)

	logger.Log.Info("Retrieval bridge completed",
		zap.Int("total_articles", len(allArticles)),
		zap.Int("required_intents", len(requiredIntents)))

	return &models.RetrievalBridgeResponse{
		RequestID: req.RequestID,
		Articles:  allArticles,
	}, nil
}

// fetchArticlesForIntent calls the appropriate retrieval service endpoint based on intent
func (s *RetrievalBridgeService) fetchArticlesForIntent(ctx context.Context, intent models.IntentEntity, req models.RetrievalBridgeRequest, logger *logger.Logger) ([]models.Article, error) {
	var endpoint string
	var queryParams string

	limit := strconv.Itoa(req.Limit)
	offset := strconv.Itoa(req.Offset)

	switch intent.Intent {
	case "category":
		if len(intent.Entities) == 0 {
			return nil, fmt.Errorf("category intent requires at least one entity")
		}
		category := intent.Entities[0]
		endpoint = fmt.Sprintf("%s/api/v1/news/category", s.retrievalServiceURL)
		queryParams = fmt.Sprintf("?category=%s&limit=%s&offset=%s", category, limit, offset)

	case "source":
		if len(intent.Entities) == 0 {
			return nil, fmt.Errorf("source intent requires at least one entity")
		}
		source := intent.Entities[0]
		endpoint = fmt.Sprintf("%s/api/v1/news/source", s.retrievalServiceURL)
		queryParams = fmt.Sprintf("?source=%s&limit=%s&offset=%s", source, limit, offset)

	case "search":
		if len(intent.Entities) == 0 {
			return nil, fmt.Errorf("search intent requires at least one entity")
		}
		query := intent.Entities[0]
		endpoint = fmt.Sprintf("%s/api/v1/news/search", s.retrievalServiceURL)
		queryParams = fmt.Sprintf("?query=%s&limit=%s&offset=%s", query, limit, offset)

	case "score":
		minScore := "0.7" // default
		if len(intent.Entities) > 0 {
			minScore = intent.Entities[0]
		}
		endpoint = fmt.Sprintf("%s/api/v1/news/score", s.retrievalServiceURL)
		queryParams = fmt.Sprintf("?min_score=%s&limit=%s&offset=%s", minScore, limit, offset)

	case "nearby":
		if len(intent.Entities) < 3 {
			return nil, fmt.Errorf("nearby intent requires [latitude, longitude, radius] entities")
		}
		latitude := intent.Entities[0]
		longitude := intent.Entities[1]
		radius := intent.Entities[2]
		endpoint = fmt.Sprintf("%s/api/v1/news/nearby", s.retrievalServiceURL)
		queryParams = fmt.Sprintf("?latitude=%s&longitude=%s&radius=%s&limit=%s&offset=%s",
			latitude, longitude, radius, limit, offset)

	default:
		return nil, fmt.Errorf("unknown intent type: %s", intent.Intent)
	}

	fullURL := endpoint + queryParams
	logger.Log.Debug("Calling retrieval service",
		zap.String("intent", intent.Intent),
		zap.String("url", fullURL))

	httpReq, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Request-ID", req.RequestID)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("retrieval service returned status %d: %s", resp.StatusCode, string(body))
	}

	var retrievalResp models.RetrievalResponse
	if err := json.NewDecoder(resp.Body).Decode(&retrievalResp); err != nil {
		return nil, err
	}

	return retrievalResp.Articles, nil
}

// findUnionArticles finds the union of articles across all sets (combines all unique articles)
func (s *RetrievalBridgeService) findUnionArticles(articleSets []map[string]models.Article, logger *logger.Logger) []models.Article {
	if len(articleSets) == 0 {
		return []models.Article{}
	}

	// Create a map to store unique articles
	uniqueArticles := make(map[string]models.Article)

	// Add all articles from all sets
	for _, articleSet := range articleSets {
		for articleID, article := range articleSet {
			uniqueArticles[articleID] = article
		}
	}

	// Convert map to slice
	allArticles := make([]models.Article, 0, len(uniqueArticles))
	for _, article := range uniqueArticles {
		allArticles = append(allArticles, article)
	}

	logger.Log.Debug("Computed union",
		zap.Int("sets_count", len(articleSets)),
		zap.Int("total_unique_articles", len(allArticles)))

	return allArticles
}
