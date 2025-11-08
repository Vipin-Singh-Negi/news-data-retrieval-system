package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"news-data-retrieval-system/internal/logger"
	"news-data-retrieval-system/internal/models"

	"go.uber.org/zap"
)

type RetrievalBridgeClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *logger.Logger
}

func NewRetrievalBridgeClient(baseURL string, log *logger.Logger) *RetrievalBridgeClient {
	return &RetrievalBridgeClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
		logger:     log,
	}
}

func (c *RetrievalBridgeClient) FetchArticles(ctx context.Context, req models.RetrievalBridgeRequest) (*models.RetrievalBridgeResponse, error) {
	loggerMap := map[string]string{"request_id": req.RequestID}
	logger := c.logger.WithFields(loggerMap)

	endpoint := fmt.Sprintf("%s/api/v1/retrieval-bridge/fetch", c.baseURL)

	logger.Log.Info("Calling Retrieval Bridge Service",
		zap.String("endpoint", endpoint),
		zap.Int("intent_count", len(req.Intents)))

	jsonData, err := json.Marshal(req)
	if err != nil {
		logger.Log.Error("Failed to marshal request", zap.Error(err))
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Log.Error("Failed to create HTTP request", zap.Error(err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Request-ID", req.RequestID)

	logger.Log.Debug("Sending HTTP request to Retrieval Bridge",
		zap.String("method", "POST"),
		zap.String("url", endpoint))

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		logger.Log.Error("HTTP request failed", zap.Error(err))
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		logger.Log.Error("Retrieval Bridge returned error",
			zap.Int("status_code", resp.StatusCode),
			zap.String("response_body", string(body)))
		return nil, fmt.Errorf("Retrieval Bridge returned %d: %s", resp.StatusCode, string(body))
	}

	var bridgeResp models.RetrievalBridgeResponse
	if err := json.NewDecoder(resp.Body).Decode(&bridgeResp); err != nil {
		logger.Log.Error("Failed to decode response", zap.Error(err))
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logger.Log.Info("Retrieval Bridge response received",
		zap.Int("articles_count", len(bridgeResp.Articles)))

	return &bridgeResp, nil
}
