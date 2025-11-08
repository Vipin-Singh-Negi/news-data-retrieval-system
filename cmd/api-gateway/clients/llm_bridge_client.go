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

type LLMBridgeClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewLLMBridgeClient(baseURL string) *LLMBridgeClient {
	return &LLMBridgeClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

func (c *LLMBridgeClient) ExtractIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/llm/extract", bytes.NewBuffer(jsonData))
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
		return nil, fmt.Errorf("LLM Bridge returned %d: %s", resp.StatusCode, string(body))
	}

	var extractionResp models.LlmExtractionResponse
	if err := json.NewDecoder(resp.Body).Decode(&extractionResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &extractionResp, nil
}
