package clients

import (
"bytes"
"context"
"encoding/json"
"fmt"
"io"
"net/http"
"os"

"news-data-retrieval-system/internal/models"
)

type LLMBridgeClient struct {
	baseURL string
	client  *http.Client
}

func NewLLMBridgeClient() *LLMBridgeClient {
	llmBridgeURL := os.Getenv("LLM_BRIDGE_URL")
	if llmBridgeURL == "" {
		llmBridgePort := os.Getenv("LLM_BRIDGE_PORT")
		if llmBridgePort == "" {
			llmBridgePort = "8081"
		}
		llmBridgeURL = fmt.Sprintf("http://localhost:%s", llmBridgePort)
	}

	return &LLMBridgeClient{
		baseURL: llmBridgeURL,
		client:  &http.Client{},
	}
}

// SummarizeArticles calls the LLM Bridge to get article summaries
func (c *LLMBridgeClient) SummarizeArticles(ctx context.Context, req models.LlmSummarizationRequest) (*models.LlmSummarizationResponse, error) {
	endpoint := c.baseURL + "/api/v1/llm/summarize"

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to call LLM Bridge: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("LLM Bridge returned status %d: %s", resp.StatusCode, string(body))
	}

	var summarizationResp models.LlmSummarizationResponse
	if err := json.NewDecoder(resp.Body).Decode(&summarizationResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &summarizationResp, nil
}
