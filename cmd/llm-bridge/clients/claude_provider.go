package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"news-data-retrieval-system/internal/models"
	"news-data-retrieval-system/internal/prompts"
)

// ClaudeProvider implements LLMProvider for Anthropic Claude
type ClaudeProvider struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewClaudeProvider creates a new Claude provider
func NewClaudeProvider(apiKey, model string) *ClaudeProvider {
	if model == "" {
		model = "claude-3-haiku-20240307" // Fast and cost-effective
	}

	return &ClaudeProvider{
		apiKey:  apiKey,
		baseURL: "https://api.anthropic.com/v1",
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (p *ClaudeProvider) GetProviderName() string {
	return "claude"
}

func (p *ClaudeProvider) ExtractEntitiesAndIntent(ctx context.Context, req models.LlmExtractionRequest) (*models.LlmExtractionResponse, error) {
	claudeReq := map[string]interface{}{
		"model":      p.model,
		"max_tokens": 1024,
		"system":     prompts.ExtractionSystemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": "User Query: \"" + req.Query + "\"\n\nYour JSON Response:"},
		},
	}

	jsonData, err := json.Marshal(claudeReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", p.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("Claude API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Claude API returned %d: %s", resp.StatusCode, string(body))
	}

	var claudeResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&claudeResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return nil, fmt.Errorf("Claude returned no content")
	}

	var extractedData struct {
		Data []models.IntentEntity `json:"data"`
	}

	content := claudeResp.Content[0].Text
	// Clean up markdown if present
	start := bytes.IndexByte([]byte(content), '{')
	end := bytes.LastIndexByte([]byte(content), '}')
	if start >= 0 && end > start {
		content = content[start : end+1]
	}

	if err := json.Unmarshal([]byte(content), &extractedData); err != nil {
		log.Printf("Failed to parse Claude response as JSON: %s", content)
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &models.LlmExtractionResponse{
		RequestID: req.RequestID,
		Data:      extractedData.Data,
	}, nil
}

func (p *ClaudeProvider) SummarizeArticles(ctx context.Context, articles []models.Article) ([]models.Article, error) {
	summarized := make([]models.Article, len(articles))

	for i, article := range articles {
		userPrompt := prompts.GetSummarizationPrompt(article.Title, article.Description)

		claudeReq := map[string]interface{}{
			"model":      p.model,
			"max_tokens": 150,
			"system":     prompts.SummarizationSystemPrompt,
			"messages": []map[string]string{
				{"role": "user", "content": userPrompt},
			},
		}

		jsonData, _ := json.Marshal(claudeReq)
		httpReq, _ := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewBuffer(jsonData))
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("x-api-key", p.apiKey)
		httpReq.Header.Set("anthropic-version", "2023-06-01")

		resp, err := p.httpClient.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("Claude API request failed for article %s: %w", article.ID, err)
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("Claude API returned %d for article %s", resp.StatusCode, article.ID)
		}

		var claudeResp struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&claudeResp); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}
		resp.Body.Close()

		if len(claudeResp.Content) > 0 {
			article.LlmSummary = claudeResp.Content[0].Text
		} else {
			article.LlmSummary = "Summary not available"
		}

		summarized[i] = article
	}

	return summarized, nil
}
