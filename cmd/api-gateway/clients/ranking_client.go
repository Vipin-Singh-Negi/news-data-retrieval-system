package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"news-data-retrieval-system/internal/models"
)

type RankingClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewRankingClient(baseURL string) *RankingClient {
	return &RankingClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *RankingClient) RankArticles(ctx context.Context, req models.RankingRequest) (*models.RankingResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/rank", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Ranking Service returned %d: %s", resp.StatusCode, string(body))
	}

	var rankingResp models.RankingResponse
	if err := json.NewDecoder(resp.Body).Decode(&rankingResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &rankingResp, nil
}
