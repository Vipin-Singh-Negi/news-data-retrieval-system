package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"go.uber.org/zap"
)

type RetrievalClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *logger.Logger
}

func NewRetrievalClient(baseURL string, log *logger.Logger) *RetrievalClient {
	return &RetrievalClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
		logger:     log,
	}
}

func (c *RetrievalClient) RetrieveArticles(ctx context.Context, req models.RetrievalRequest) (*models.RetrievalResponse, error) {
	// Route to appropriate endpoint based on intent
	var endpoint string
	var httpReq *http.Request
	var err error

	loggerMap := map[string]string{"request_id": req.RequestID}
	logger := c.logger.WithFields(loggerMap)

	switch req.Intent {
	case "category":
		// Extract category from entities or search query
		category := extractCategoryFromRequest(req)
		endpoint = fmt.Sprintf("%s/api/v1/news/category?category=%s&request_id=%s&limit=20&offset=0",
			c.baseURL, url.QueryEscape(category), req.RequestID)
		logger.Log.Info("Calling Retrieval Service - Category endpoint",
			zap.String("endpoint", endpoint),
			zap.String("category", category),
			zap.String("intent", req.Intent))
		httpReq, err = http.NewRequestWithContext(ctx, "GET", endpoint, nil)

	case "source":
		// Extract source from entities or search query
		source := extractSourceFromRequest(req)
		endpoint = fmt.Sprintf("%s/api/v1/news/source?source=%s&request_id=%s&limit=20&offset=0",
			c.baseURL, url.QueryEscape(source), req.RequestID)
		logger.Log.Info("Calling Retrieval Service - Source endpoint",
			zap.String("endpoint", endpoint),
			zap.String("source", source),
			zap.String("intent", req.Intent))
		httpReq, err = http.NewRequestWithContext(ctx, "GET", endpoint, nil)

	case "score":
		// Default minimum score 0.7
		endpoint = fmt.Sprintf("%s/api/v1/news/score?min_score=0.7&request_id=%s&limit=20&offset=0",
			c.baseURL, req.RequestID)
		logger.Log.Info("Calling Retrieval Service - Score endpoint",
			zap.String("endpoint", endpoint),
			zap.Float64("min_score", 0.7),
			zap.String("intent", req.Intent))
		httpReq, err = http.NewRequestWithContext(ctx, "GET", endpoint, nil)

	case "nearby":
		// Extract location from entities (lat, lon)
		lat, lon := extractLocationFromRequest(req)
		endpoint = fmt.Sprintf("%s/api/v1/news/nearby?lat=%s&lon=%s&radius=10000&request_id=%s&limit=20&offset=0",
			c.baseURL, lat, lon, req.RequestID)
		logger.Log.Info("Calling Retrieval Service - Nearby endpoint",
			zap.String("endpoint", endpoint),
			zap.String("latitude", lat),
			zap.String("longitude", lon),
			zap.String("radius_meters", "10000"),
			zap.String("intent", req.Intent))
		httpReq, err = http.NewRequestWithContext(ctx, "GET", endpoint, nil)

	case "search":
		fallthrough
	default:
		// Use search endpoint for general queries
		endpoint = fmt.Sprintf("%s/api/v1/news/search?query=%s&request_id=%s&limit=20&offset=0",
			c.baseURL, url.QueryEscape(req.SearchQuery), req.RequestID)
		logger.Log.Info("Calling Retrieval Service - Search endpoint",
			zap.String("endpoint", endpoint),
			zap.String("query", req.SearchQuery),
			zap.String("intent", req.Intent))
		httpReq, err = http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	}

	if err != nil {
		logger.Log.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	logger.Log.Debug("Sending HTTP request to Retrieval Service",
		zap.String("method", "GET"),
		zap.String("url", endpoint))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Retrieval Service returned %d: %s", resp.StatusCode, string(body))
	}

	var retrievalResp models.RetrievalResponse
	if err := json.NewDecoder(resp.Body).Decode(&retrievalResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &retrievalResp, nil
}

// extractCategoryFromRequest extracts the category from entities or search query
func extractCategoryFromRequest(req models.RetrievalRequest) string {
	if len(req.Entities) > 0 {
		return req.Entities[0]
	}
	// Parse from search query (e.g., "business category news" -> "business")
	// Simple extraction, can be enhanced
	return req.SearchQuery
}

// extractSourceFromRequest extracts the source from entities or search query
func extractSourceFromRequest(req models.RetrievalRequest) string {
	if len(req.Entities) > 0 {
		return req.Entities[0]
	}
	return req.SearchQuery
}

// extractLocationFromRequest extracts lat/lon from entities
// Expected format: entities[0] = "37.4220", entities[1] = "-122.0840"
func extractLocationFromRequest(req models.RetrievalRequest) (string, string) {
	if len(req.Entities) >= 2 {
		return req.Entities[0], req.Entities[1]
	}
	// Default to Palo Alto coordinates if not provided
	return "37.4220", "-122.0840"
}
